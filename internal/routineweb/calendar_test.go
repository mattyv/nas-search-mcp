package routineweb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

type calendarFixture struct {
	*plannerFixture
	data      routine.Calendar
	sourceErr error
	reads     int
}

func (f *calendarFixture) Calendar(context.Context) (routine.Calendar, error) {
	f.reads++
	return f.data, f.sourceErr
}
func calendarHandler(t *testing.T) (http.Handler, *calendarFixture) {
	t.Helper()
	_, planner := plannerHandler(t)
	day := time.Date(2027, 1, 4, 0, 0, 0, 0, hongKong)
	f := &calendarFixture{plannerFixture: planner, data: routine.Calendar{
		Revision: 17, Demo: true, Enabled: true,
		Events: []routine.CalendarEvent{
			{Key: strings.Repeat("a", 64), Title: "Secret <actual title>", Start: day.Add(8 * time.Hour).UnixMilli(), End: day.Add(9 * time.Hour).UnixMilli()},
			{Key: strings.Repeat("b", 64), Title: "Long break", Start: day.AddDate(0, 0, 1).UnixMilli(), End: day.AddDate(0, 0, 3).UnixMilli(), AllDay: true},
		},
		Saved: []routine.CalendarEvent{
			{Key: strings.Repeat("c", 64), Title: "Never render saved titles", Label: "Pack <bag>", Start: day.Add(22 * time.Hour).UnixMilli(), End: day.Add(25 * time.Hour).UnixMilli()},
			{Key: strings.Repeat("d", 64), Start: day.UnixMilli(), End: day.AddDate(0, 0, 1).UnixMilli(), AllDay: true},
		},
	}}
	h, err := New(f, origin, parents)
	if err != nil {
		t.Fatal(err)
	}
	return h, f
}
func calendarRequest(form url.Values) *http.Request {
	r := request(parents[1], form)
	r.URL.Path = "/calendar"
	return r
}
func eventForm(e routine.CalendarEvent) url.Values {
	fields := url.Values{"revision": {"17"}, "action": {"calendar"}, "key": {e.Key}, "start": {strconv.FormatInt(e.Start, 10)}, "end": {strconv.FormatInt(e.End, 10)}}
	if !e.AllDay {
		fields.Set("label", "  Brush teeth  ")
	}
	return fields
}
func TestCalendarPage(t *testing.T) {
	h, f := calendarHandler(t)
	contains(t, response(t, h, planRequest(nil), 200), `href="/calendar"`)
	if f.reads != 0 {
		t.Fatal("planner requested external events")
	}
	body := response(t, h, calendarRequest(nil), 200)
	contains(t, body, `href="/planner"`, "fictional", "Hong Kong", "Secret &lt;actual title&gt;", "8:00 AM – 9:00 AM", "Tue, 5 Jan 2027 – Wed, 6 Jan 2027", "Mon, 4 Jan 2027 · All day", "Tue, 5 Jan 2027 · 1:00 AM", "Pack &lt;bag&gt;", "Day off", `name="revision" value="17"`, `name="label" maxlength="48" required`, `value="delete-calendar"`, "date exceptions")
	if strings.Count(body, "Secret") != 1 || strings.Contains(body, "Never render saved titles") || strings.Count(body, `name="label"`) != 1 || len(f.writes) > 0 {
		t.Fatal("title leaked into form, incorrect all-day label or mutation on GET")
	}
	partial, _ := plannerHandler(t)
	if strings.Contains(response(t, partial, planRequest(nil), 200), `href="/calendar"`) {
		t.Fatal("exposed unavailable navigation")
	}
	response(t, partial, calendarRequest(nil), 404)
}
func TestCalendarWrites(t *testing.T) {
	h, f := calendarHandler(t)
	for i, e := range f.data.Events {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, calendarRequest(eventForm(e)))
		if w.Code != 303 || w.Header().Get("Location") != "/calendar" {
			t.Fatalf("unexpected response %d, %s", w.Code, w.Body)
		}
		want := routine.PlanChange{Actor: parents[1], Expected: 17, Action: "calendar", Event: routine.CalendarEvent{Key: e.Key, Start: e.Start, End: e.End}}
		if !e.AllDay {
			want.Event.Label = "Brush teeth"
		}
		if len(f.writes) != i+1 || f.writes[i].Event != want.Event || f.writes[i].Actor != want.Actor || f.writes[i].Expected != want.Expected || f.writes[i].Action != want.Action {
			t.Fatal(f.writes)
		}
	}
	if f.reads != 0 {
		t.Fatal("browser adapter fetched events again on successful writes")
	}
}
func TestCalendarSavedWhenOffline(t *testing.T) {
	h, f := calendarHandler(t)
	f.sourceErr = errors.New("sensitive upstream details")
	body := response(t, h, calendarRequest(nil), 200)
	contains(t, body, "Calendar source unavailable", "Pack &lt;bag&gt;", `value="delete-calendar"`)
	if strings.Contains(body, "upstream") || strings.Contains(body, "Secret") {
		t.Fatal("source error or unreliable new events exposed")
	}
	key := f.data.Saved[0].Key
	form := url.Values{"action": {"delete-calendar"}, "key": {key}, "revision": {"17"}}
	response(t, h, calendarRequest(form), 303)
	if len(f.writes) != 1 || f.writes[0].Action != "delete-calendar" || f.writes[0].Event != (routine.CalendarEvent{Key: key}) || f.writes[0].Actor != parents[1] || f.writes[0].Expected != 17 {
		t.Fatal(f.writes)
	}
	f.data.Enabled = false
	f.sourceErr = nil
	body = response(t, h, calendarRequest(nil), 200)
	contains(t, body, "Calendar import is off", "Pack &lt;bag&gt;")
	if strings.Contains(body, "Secret") {
		t.Fatal("disabled source rendered candidates")
	}
}
func TestCalendarSecurityAndErrors(t *testing.T) {
	h, f := calendarHandler(t)
	post := eventForm(f.data.Events[0])
	r := calendarRequest(nil)
	r.Header.Del("Tailscale-User-Login")
	response(t, h, r, 403)
	r = calendarRequest(post)
	r.Header.Set("Origin", "https://other.invalid")
	response(t, h, r, 403)
	r = calendarRequest(post)
	r.Header.Set("Content-Type", "text/plain")
	response(t, h, r, 415)
	for field, value := range map[string]string{"revision": "invalid", "key": "abc", "start": "x", "end": "x", "action": "template", "title": "Secret", "label": "  "} {
		bad := eventForm(f.data.Events[0])
		bad.Set(field, value)
		response(t, h, calendarRequest(bad), 400)
	}
	bad := eventForm(f.data.Events[0])
	bad.Add("revision", "18")
	response(t, h, calendarRequest(bad), 400)
	bad = eventForm(f.data.Events[0])
	bad.Set("action", "delete-calendar")
	response(t, h, calendarRequest(bad), 400)
	if len(f.writes) > 0 {
		t.Fatal("unauthorized or malformed change sent")
	}
	for status, code := range map[string]int{"stale": 409, "invalid": 400, "active": 409, "unavailable": 503} {
		f.status = status
		contains(t, response(t, h, calendarRequest(post), code), `role="alert"`, "Pack &lt;bag&gt;")
	}
}

func TestCalendarFollowDisplay(t *testing.T) {
	h, f := calendarHandler(t)
	f.data.Saved[0].Follow = true
	body := response(t, h, calendarRequest(nil), 200)
	contains(t, body, "Follow changes", "Following", "Fixed copy", "Stop following", "Refresh followed events", "manual refresh only", "explicit cancellation", "missing event")
	if strings.Count(body, `name="follow"`) != 2 || strings.Contains(body, "checked") || strings.Count(body, `value="freeze-calendar"`) != 1 || strings.Count(body, `value="refresh-calendar"`) != 1 {
		t.Fatal("expected one unchecked option per import, one stop for a followed event and one global refresh")
	}
	if strings.Contains(body, "Last automatic check") || strings.Contains(body, "every 15 minutes") {
		t.Error("demo has no automatic checks")
	}
	f.data.Demo = false
	f.data.LastCheck = "4 Jan 2027 · 08:15 <review>"
	body = response(t, h, calendarRequest(nil), 200)
	contains(t, body, "every 15 minutes", "Last automatic check", "4 Jan 2027 · 08:15 &lt;review&gt;")
	if strings.Contains(body, "manual refresh only") {
		t.Error("non-demo page showed preview text")
	}
	f.sourceErr = errors.New("private credentials")
	body = response(t, h, calendarRequest(nil), 200)
	contains(t, body, "Calendar source unavailable", "Stop following")
	if len(f.writes) > 0 {
		t.Fatal("rendering controls changed calendar")
	}
}
func TestCalendarFollowChanges(t *testing.T) {
	h, f := calendarHandler(t)
	for i, e := range f.data.Events {
		form := eventForm(e)
		form.Set("follow", "on")
		response(t, h, calendarRequest(form), 303)
		c := f.writes[i]
		if c.Action != "calendar" || !c.Event.Follow || c.Event.Start != e.Start || c.Event.Key != e.Key || c.Actor != parents[1] || c.Expected != 17 {
			t.Fatal(c)
		}
	}
	key := f.data.Saved[0].Key
	stop := url.Values{"action": {"freeze-calendar"}, "key": {key}, "revision": {"17"}}
	refresh := url.Values{"action": {"refresh-calendar"}, "revision": {"18"}}
	response(t, h, calendarRequest(stop), 303)
	response(t, h, calendarRequest(refresh), 303)
	if len(f.writes) != 4 {
		t.Fatal(f.writes)
	}
	if c := f.writes[2]; c.Action != "freeze-calendar" || c.Actor != parents[1] || c.Expected != 17 || c.Event != (routine.CalendarEvent{Key: key}) {
		t.Fatal(c)
	}
	if c := f.writes[3]; c.Action != "refresh-calendar" || c.Actor != parents[1] || c.Expected != 18 || c.Event != (routine.CalendarEvent{}) {
		t.Fatal(c)
	}
	f.status = "unchanged"
	contains(t, response(t, h, calendarRequest(refresh), 200), "No changes found")
	f.status = "review"
	contains(t, response(t, h, calendarRequest(refresh), 409), "missing", "changed", "All saved copies are unchanged")
}
func TestCalendarFollowRejectMixedForms(t *testing.T) {
	h, f := calendarHandler(t)
	form := eventForm(f.data.Events[0])
	form.Set("follow", "off")
	response(t, h, calendarRequest(form), 400)
	form.Set("follow", "on")
	form.Add("follow", "on")
	response(t, h, calendarRequest(form), 400)
	key := f.data.Saved[0].Key
	for _, bad := range []url.Values{
		{"action": {"refresh-calendar"}, "revision": {"17"}, "key": {key}},
		{"action": {"refresh-calendar"}, "revision": {"17"}, "follow": {"on"}},
		{"action": {"freeze-calendar"}, "revision": {"17"}},
		{"action": {"freeze-calendar"}, "revision": {"17"}, "key": {key}, "follow": {"on"}},
		{"action": {"delete-calendar"}, "revision": {"17"}, "key": {key}, "follow": {"on"}},
	} {
		response(t, h, calendarRequest(bad), 400)
	}
	if len(f.writes) != 0 {
		t.Fatal("malformed change sent")
	}
}
