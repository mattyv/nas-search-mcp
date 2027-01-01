// Package routineweb serves a private parent page on a dedicated origin.
// Only the trusted Tailscale Serve proxy may reach this listener. Direct
// callers can forge the identity header. Never expose it on the LAN.
package routineweb

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"errors"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routine"
)

type Service interface {
	Snapshot(context.Context) (routine.State, error)
	Apply(context.Context, routine.Command) (routine.Result, error)
}

type server struct {
	service       Service
	plans         plannerService
	calendar      CalendarService
	google        GoogleLink
	update, voice http.Handler
	origin        string
	parents       []string
}

func New(service Service, origin string, parents []string) (http.Handler, error) {
	return NewWithParentTools(service, origin, parents, nil, nil, nil)
}

func NewWithParentTools(service Service, origin string, parents []string, google GoogleLink, update, voice http.Handler) (http.Handler, error) {
	if service == nil || !validOrigin(origin) || len(parents) == 0 {
		return nil, errors.New("routineweb requires a clock service, HTTPS origin and parent logins")
	}
	for _, login := range parents {
		if strings.TrimSpace(login) == "" || len(login) > 320 {
			return nil, errors.New("invalid parent login")
		}
	}
	plans, _ := service.(plannerService)
	calendar, _ := service.(CalendarService)
	return &server{voice: voice, update: update, google: google, service: service, plans: plans, calendar: calendar, origin: origin, parents: append([]string(nil), parents...)}, nil
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Content-Type-Options", "nosniff")
	actor := s.parent(r)
	if actor == "" {
		http.Error(w, "Parent access required.", 403)
		return
	}
	tool := s.update
	if r.URL.Path == "/voice" {
		tool = s.voice
	}
	if (r.URL.Path == "/tablet-update" || r.URL.Path == "/voice") && tool != nil {
		if r.Method != http.MethodPost && r.Method != http.MethodGet {
			http.Error(w, "Unsupported method.", http.StatusMethodNotAllowed)
			return
		}
		if r.Method == http.MethodPost && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != s.origin) {
			http.Error(w, "Use the clock page to make changes.", http.StatusForbidden)
			return
		}
		tool.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/calendar/google" && s.google != nil {
		s.googleConnection(w, r)
		return
	}
	planning := r.URL.Path == plannerPath && s.plans != nil
	calendar := r.URL.Path == calendarPath && s.calendar != nil
	if r.URL.Path != "/" && !planning && !calendar {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		if calendar {
			s.showCalendar(w, r, 200, "")
			return
		}
		if planning {
			s.showPlanner(w, r, 200, "")
			return
		}
		state, err := s.service.Snapshot(r.Context())
		if err != nil {
			unavailable(w)
			return
		}
		s.render(w, 200, page{State: state})
	case http.MethodPost:
		if !s.readForm(w, r) {
			return
		}
		if calendar {
			s.editCalendar(w, r, actor)
			return
		}
		if planning {
			s.editPlanner(w, r, actor)
			return
		}
		s.submit(w, r, actor)
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, "Unsupported method.", 405)
	}
}

func (s *server) readForm(w http.ResponseWriter, r *http.Request) bool {
	if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != s.origin {
		http.Error(w, "Use the clock page to make changes.", 403)
		return false
	}
	format, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || format != "application/x-www-form-urlencoded" {
		http.Error(w, "Expected a form.", 415)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if r.ParseForm() != nil {
		badForm(w)
		return false
	}
	return true
}

func (s *server) submit(w http.ResponseWriter, r *http.Request, actor string) {
	cmd, ok := command(r.PostForm, actor)
	if !ok {
		badForm(w)
		return
	}
	result, err := s.service.Apply(r.Context(), cmd)
	if err != nil {
		unavailable(w)
		return
	}
	switch result.Status {
	case "applied", "replay":
		http.Redirect(w, r, "/", http.StatusSeeOther)
	case "conflict":
		s.render(w, 409, page{State: result.State, Pending: &cmd.Plan})
	case "stale", "reused":
		s.render(w, 409, page{State: result.State, Notice: "The routine changed. Review the current activity before trying again."})
	case "invalid":
		s.render(w, 400, page{State: result.State, Notice: "Check the time and duration, then try again."})
	default:
		unavailable(w)
	}
}

// HTTP boundary. Identity comes exclusively from the private proxy.
func validOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(origin, "?#") && origin == "https://"+u.Host
}

func (s *server) parent(r *http.Request) string {
	if len(r.Header.Values("Tailscale-User-Login")) != 1 || len(r.Header.Values("Tailscale-Funnel-Request")) != 0 {
		return ""
	}
	login := r.Header.Get("Tailscale-User-Login")
	for _, parent := range s.parents {
		if policy.EditorAllowed(login, parent) {
			return login
		}
	}
	return ""
}

var commandID = regexp.MustCompile("^[A-Z2-7]{26}$")
var hongKong = time.FixedZone("HKT", 8*60*60)

func command(f url.Values, actor string) (routine.Command, bool) {
	for _, v := range f {
		if len(v) != 1 {
			return routine.Command{}, false
		}
	}
	rev, err := strconv.ParseInt(f.Get("revision"), 10, 64)
	cmd := routine.Command{ID: f.Get("id"), Expected: rev, Choice: f.Get("choice"), Actor: actor, Device: "web"}
	cmd.Plan.Name = strings.TrimSpace(f.Get("name"))
	if err != nil || !commandID.MatchString(cmd.ID) || cmd.Plan.Name == "" || !utf8.ValidString(cmd.Plan.Name) || utf8.RuneCountInString(cmd.Plan.Name) > 48 {
		return cmd, false
	}
	if f.Has("minutes") {
		minutes, err := strconv.ParseInt(f.Get("minutes"), 10, 32)
		if err != nil || !policy.RoutineMinutes(minutes) || f.Has("date") || f.Has("time") {
			return cmd, false
		}
		cmd.Plan.Duration = minutes * time.Minute.Milliseconds()
	} else {
		end, err := time.ParseInLocation("2006-01-02T15:04", f.Get("date")+"T"+f.Get("time"), hongKong)
		if err != nil {
			return cmd, false
		}
		cmd.Plan.Deadline = end.UnixMilli()
	}
	return cmd, true
}

func badForm(w http.ResponseWriter) {
	http.Error(w, "Check the activity and time. Return to the clock and try again.", 400)
}
func unavailable(w http.ResponseWriter) {
	http.Error(w, "Unable to reach the clock. Refresh before trying again.", 503)
}

// PreviewOrigin is reserved for the temporary loopback demo.
const PreviewOrigin = "https://preview.invalid"

type page struct {
	Preview    bool
	HasVoice   bool
	HasPlanner bool
	routine.State
	Pending *routine.Plan
	Notice  string
}

func (s *server) render(w http.ResponseWriter, status int, data page) {
	data.Preview = s.origin == PreviewOrigin
	data.HasVoice = s.voice != nil
	data.HasPlanner = s.plans != nil
	renderPage(w, status, screen, data)
}

func renderPage(w http.ResponseWriter, status int, view *template.Template, data any) {
	var body bytes.Buffer
	if err := view.Execute(&body, data); err != nil {
		unavailable(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	body.WriteTo(w)
}

func local(ms int64) time.Time { return time.UnixMilli(ms).In(hongKong) }
func minutes(ms int64) uint64  { _, m := policy.Countdown(0, ms); return m }

//go:embed page.html
var markup string
var screen = template.Must(template.New("clock").Funcs(template.FuncMap{
	"id": rand.Text, "minutes": minutes,
	"remaining": func(now, end int64) uint64 { _, m := policy.Countdown(now, end); return m },
	"date":      func(ms int64) string { return local(ms).Format(time.DateOnly) },
	"time":      func(ms int64) string { return local(ms).Format("15:04") },
	"clock":     func(ms int64) string { return local(ms).Format("3:04 PM") },
	"stamp":     func(ms int64) string { return local(ms).Format("2 Jan · 3:04 PM") },
}).Parse(markup))
