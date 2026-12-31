package routineweb

import (
	"context"
	_ "embed"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const calendarPath = "/calendar"

// CalendarService can return saved imports even when the source is unavailable.
type CalendarService interface {
	Calendar(context.Context) (routine.Calendar, error)
	ChangePlan(context.Context, routine.PlanChange) (string, error)
}

type calendarPage struct {
	routine.Calendar
	SourceDown bool
	Notice     string
}

func (s *server) showCalendar(w http.ResponseWriter, r *http.Request, status int, notice string) {
	data, err := s.calendar.Calendar(r.Context())
	renderPage(w, status, calendarScreen, calendarPage{Calendar: data, SourceDown: err != nil, Notice: notice})
}

func (s *server) editCalendar(w http.ResponseWriter, r *http.Request, actor string) {
	change, ok := calendarChange(r.PostForm, actor)
	if !ok {
		http.Error(w, "Check the event and display name. Return to the calendar and try again.", 400)
		return
	}
	status, err := s.calendar.ChangePlan(r.Context(), change)
	if err != nil {
		unavailable(w)
		return
	}
	switch status {
	case "applied":
		http.Redirect(w, r, calendarPath, http.StatusSeeOther)
	case "stale":
		s.showCalendar(w, r, 409, "The plan or event changed. Review the latest times before trying again.")
	case "active":
		s.showCalendar(w, r, 409, "This would interrupt the current step. Try again when it ends.")
	case "invalid":
		s.showCalendar(w, r, 400, "No changes saved. Check the event, display name and any overlapping imports.")
	case "unavailable":
		s.showCalendar(w, r, 503, "Could not verify the selected event. Saved dates are unchanged.")
	default:
		unavailable(w)
	}
}

var eventKey = regexp.MustCompile("^[0-9a-f]{64}$")

// Only accept the selected source key, its reviewed times and a parent label.
// The store rechecks those times and whether the event is all-day.
func calendarChange(f url.Values, actor string) (routine.PlanChange, bool) {
	for _, values := range f {
		if len(values) != 1 {
			return routine.PlanChange{}, false
		}
	}
	revision, err := strconv.ParseInt(f.Get("revision"), 10, 64)
	change := routine.PlanChange{Actor: actor, Expected: revision, Action: f.Get("action")}
	change.Event.Key = f.Get("key")
	if err != nil || !eventKey.MatchString(change.Event.Key) {
		return change, false
	}
	if change.Action == "delete-calendar" {
		return change, len(f) == 3
	}
	if change.Action != "calendar" {
		return change, false
	}
	start, startErr := strconv.ParseInt(f.Get("start"), 10, 64)
	end, endErr := strconv.ParseInt(f.Get("end"), 10, 64)
	if startErr != nil || endErr != nil {
		return change, false
	}
	change.Event.Start, change.Event.End = start, end
	if !f.Has("label") {
		return change, len(f) == 5
	}
	label := strings.TrimSpace(f.Get("label"))
	change.Event.Label = label
	return change, len(f) == 6 && label != "" && utf8.ValidString(label) && utf8.RuneCountInString(label) <= 48
}

func calendarRange(e routine.CalendarEvent) string {
	const date = "Mon, 2 Jan 2006"
	const clock = "3:04 PM"
	start, end := local(e.Start), local(e.End)
	if e.AllDay {
		// Source end is exclusive. Show the last day covered, not the return date.
		last := end.Add(-time.Millisecond)
		if start.Format(date) == last.Format(date) {
			return start.Format(date) + " · All day"
		}
		return start.Format(date) + " – " + last.Format(date) + " · All day"
	}
	endFormat := clock
	if start.Format(date) != end.Format(date) {
		endFormat = date + " · " + clock
	}
	return start.Format(date+" · "+clock) + " – " + end.Format(endFormat)
}

//go:embed calendar.html
var calendarMarkup string
var calendarScreen = template.Must(template.New("calendar").Funcs(template.FuncMap{"when": calendarRange}).Parse(calendarMarkup))
