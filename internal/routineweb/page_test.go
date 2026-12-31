package routineweb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const origin = "https://clock.example"

var parents = []string{"first@example.net", "second@example.net"}

type recorded struct {
	reply   routine.Result
	calls   []routine.Command
	failure error
}

func (m *recorded) Snapshot(context.Context) (routine.State, error) { return m.reply.State, m.failure }
func (m *recorded) Apply(_ context.Context, c routine.Command) (routine.Result, error) {
	m.calls = append(m.calls, c)
	return m.reply, m.failure
}

func fixture() *recorded {
	now := time.Date(2026, 12, 30, 23, 10, 0, 0, time.UTC).UnixMilli()
	return &recorded{reply: routine.Result{Status: "conflict", State: routine.State{Now: now, Revision: 7,
		Current: &routine.Activity{Actor: parents[0], Plan: routine.Plan{Name: "Get dressed"}, Started: now - 60000, Ends: now + 900000},
		Queue:   []routine.Plan{{Name: "Breakfast <cereal>", Duration: 1200000}}}}}
}

func (s *recorded) handler(t *testing.T) http.Handler {
	t.Helper()
	h, e := New(s, origin, parents)
	if e != nil {
		t.Fatal(e)
	}
	return h
}

func request(actor string, form url.Values) *http.Request {
	r := httptest.NewRequest("GET", origin+"/", nil)
	if form != nil {
		r = httptest.NewRequest("POST", origin+"/", strings.NewReader(form.Encode()))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	r.Header.Set("Tailscale-User-Login", actor)
	return r
}

func response(t *testing.T, h http.Handler, r *http.Request, want int) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("HTTP %d, want %d no-store, headers %v", w.Code, want, w.Header())
	}
	return w.Body.String()
}
func contains(t *testing.T, body string, words ...string) {
	t.Helper()
	for _, word := range words {
		if !strings.Contains(body, word) {
			t.Errorf("page missing %q", word)
		}
	}
}

func TestParentScreen(t *testing.T) {
	h := fixture().handler(t)
	for _, actor := range parents {
		body := response(t, h, request(actor, nil), 200)
		contains(t, body, "Get dressed", parents[0], "7:09 AM", "7:25 AM", "15 min", "Breakfast &lt;cereal&gt;", "20 min", "2026-12-31", `name="revision" value="7"`, `name="time"`, `name="minutes"`, `name="viewport"`)
		if len(regexp.MustCompile(`name="id" value="[A-Z2-7]{26}"`).FindAllString(body, -1)) != 3 {
			t.Fatal("missing command IDs")
		}
	}
	r := request(parents[0], nil)
	r.URL.Path = "/memories"
	response(t, h, r, 404)
}
func TestTVTimeQuickOption(t *testing.T) {
	s := fixture()
	h := s.handler(t)
	body := response(t, h, request(parents[0], nil), 200)
	formPattern := regexp.MustCompile(`(?s)<form method="post" action="/">\s*<h2>TV time</h2>(.*?)</form>`)
	match := formPattern.FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatal("missing TV time quick option")
	}
	contains(t, match[1], `name="choice" value="start"`, `name="name" value="TV time"`, `name="minutes" type="number"`, `value="15"`, `name="revision" value="7"`)

	f := form()
	f.Set("name", "TV time")
	f.Set("minutes", "20")
	body = response(t, h, request(parents[1], f), 409)
	contains(t, body, "TV time", "20 min", "Keep", "Replace", "Queue", `name="minutes" value="20"`)
	if len(s.calls) != 1 || s.calls[0].Plan != (routine.Plan{Name: "TV time", Duration: 1200000}) || s.calls[0].Choice != "start" {
		t.Fatalf("commands: %#v", s.calls)
	}
}

func form() url.Values {
	return url.Values{"id": {"HT2HCUV6OEOCX7MTGIBYISWAAQ"}, "choice": {"start"}, "revision": {"7"}, "name": {"Playtime"}, "minutes": {"10"}}
}
func TestAccess(t *testing.T) {
	s := fixture()
	h := s.handler(t)
	for _, actor := range []string{"", "stranger@example.net"} {
		response(t, h, request(actor, nil), 403)
	}
	for _, header := range []string{"Tailscale-Funnel-Request", "Origin", "Tailscale-User-Login"} {
		r := request(parents[0], form())
		r.Header.Add(header, "wrong")
		response(t, h, r, 403)
	}
	r := request(parents[0], form())
	r.Header.Del("Origin")
	response(t, h, r, 403)
	r = request(parents[0], form())
	r.Header.Set("Content-Type", "application/json")
	response(t, h, r, 415)
	if len(s.calls) > 0 {
		t.Fatal("unauthorized write")
	}
}
func TestBadConfig(t *testing.T) {
	for _, o := range []string{"http://insecure", "https://example.com/path", "https://user@host", ""} {
		if _, err := New(fixture(), o, parents); err == nil {
			t.Errorf("invalid origin accepted %s", o)
		}
	}
	if _, err := New(fixture(), origin, nil); err == nil {
		t.Fatal("missing parent list accepted")
	}
}

func TestConflictThenStale(t *testing.T) {
	s := fixture()
	h := s.handler(t)
	f := form()
	f.Set("actor", "fake")
	body := response(t, h, request(parents[1], f), 409)
	contains(t, body, "Get dressed", "Playtime", "10 min", "Keep", "Replace", "Queue", `name="revision" value="7"`, `name="minutes" value="10"`)
	want := routine.Command{ID: f.Get("id"), Actor: parents[1], Device: "web", Choice: "start", Expected: 7, Plan: routine.Plan{Name: "Playtime", Duration: 600000}}
	if len(s.calls) != 1 || s.calls[0] != want {
		t.Fatalf("commands: %#v", s.calls)
	}
	s.reply.Status = "stale"
	s.reply.State.Revision = 8
	f.Set("choice", "replace")
	body = response(t, h, request(parents[1], f), 409)
	contains(t, body, "changed", `name="revision" value="8"`)
	if strings.Contains(body, `value="replace"`) || len(s.calls) != 2 || s.calls[1].Expected != 7 {
		t.Fatal("stale decision can be confirmed blindly")
	}
}

func TestDepartureAndReplay(t *testing.T) {
	f := form()
	f.Del("minutes")
	f.Set("date", "2026-12-31")
	f.Set("time", "07:45")
	f.Set("name", "Leave home")
	s := fixture()
	h := s.handler(t)
	body := response(t, h, request(parents[1], f), 409)
	contains(t, body, "7:45 AM", `name="date" value="2026-12-31"`, `name="time" value="07:45"`)
	f.Set("choice", "queue")
	for _, status := range []string{"applied", "replay"} {
		s.reply.Status = status
		response(t, h, request(parents[1], f), 303)
	}
	if len(s.calls) != 3 || s.calls[1] != s.calls[2] || s.calls[1].Choice != "queue" || s.calls[1].Plan.Deadline != s.reply.State.Now+35*60000 {
		t.Fatal(s.calls)
	}
}
func TestBadFormsAndUnavailable(t *testing.T) {
	s := fixture()
	h := s.handler(t)
	for _, field := range []string{"revision", "minutes", "id", "time", "date"} {
		f := form()
		f.Set(field, "bad")
		response(t, h, request(parents[0], f), 400)
	}
	f := form()
	f.Add("revision", "8")
	response(t, h, request(parents[0], f), 400)
	if len(s.calls) != 0 {
		t.Fatal("malformed form reached service")
	}
	s.failure = errors.New("private")
	for _, f := range []url.Values{nil, form()} {
		body := response(t, h, request(parents[0], f), 503)
		if strings.Contains(body, "private") {
			t.Fatal("service error leaked")
		}
	}
}

func TestMinuteFieldBounds(t *testing.T) {
	s := fixture()
	h := s.handler(t)
	for _, n := range []string{"1441", "0", "-5"} {
		f := form()
		f.Set("minutes", n)
		response(t, h, request(parents[0], f), 400)
	}
	if len(s.calls) > 0 {
		t.Fatal("bad minutes reached service")
	}
}
