package routine

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func selection(key string, start, end int64, day bool) CalendarEvent {
	return CalendarEvent{Key: strings.Repeat(key, 64), Title: "Private source title", Start: start, End: end, AllDay: day}
}
func (f *fixture) source(events ...CalendarEvent) {
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) { return events, nil }, false)
}
func (f *fixture) choose(e CalendarEvent, label, want string) {
	f.t.Helper()
	e.Label = label
	f.change(PlanChange{Action: "calendar", Event: e, Expected: f.week().Revision}, want)
}
func (f *fixture) calendar() Calendar {
	f.t.Helper()
	c, err := f.s.Calendar(f.t.Context())
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}

func TestCalendarTimedOverrideAndPrivacy(t *testing.T) {
	f := monday(t)
	f.morning()
	start := f.now + 75*60000
	visit := selection("a", start, start+5*60000, false)
	f.source(visit)
	if got := f.calendar(); len(got.Events) != 1 || got.Revision != 2 || !got.Enabled {
		t.Fatal(got)
	}
	f.choose(visit, "", "invalid")
	f.choose(visit, "Swim", "applied")
	d := f.week().Days[0]
	if len(d.Steps) != 5 || d.Steps[1] != (Slot{"Swim", 435, 440, false}) || d.Steps[2].Name != "Get dressed" {
		t.Fatal(d)
	}
	var doc []byte
	if err := f.s.db.QueryRow("SELECT document FROM routine_plans ORDER BY revision DESC LIMIT 1").Scan(&doc); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(doc), visit.Title) {
		t.Fatal("persisted Google title")
	}
	wire, _ := json.Marshal(f.offline())
	if strings.Contains(string(wire), visit.Title) || strings.Contains(string(wire), visit.Key) {
		t.Fatal("leaked calendar details to display")
	}
	f.save(Template{"Exception", []Step{{"Pack", 2}}})
	f.addRule(Rule{Date: "2027-01-04", Template: "Exception", End: 438}, "applied")
	if got := f.week().Days[0].Steps; len(got) != 7 || got[2].Name != "Pack" || got[3].Name != "Swim" {
		t.Fatal(got)
	}
	f.s.Close()
	f.open()
	if saved := f.calendar().Saved; len(saved) != 1 || saved[0].Title != "" {
		t.Fatal(saved)
	}
	f.change(PlanChange{Action: "delete-calendar", Expected: 5, Event: CalendarEvent{Key: visit.Key}}, "applied")
	if got := f.week().Days[0].Steps; len(got) != 5 || got[1].Name != "Pack" {
		t.Fatal(got)
	}
}

func TestCalendarAllDayAndCrossMidnight(t *testing.T) {
	f := monday(t)
	f.morning()
	midnight := f.now - 6*3600000
	const day = 86400000
	off := selection("b", midnight, midnight+2*day, true)
	late := selection("c", midnight+day-600000, midnight+day+300000, false)
	f.source(off, late)
	f.choose(off, "No", "invalid")
	f.choose(off, "", "applied")
	f.choose(late, "Travel", "applied")
	w := f.week()
	if len(w.Days[0].Steps) != 1 || w.Days[0].Steps[0] != (Slot{"Travel", 1430, 1440, false}) || len(w.Days[1].Steps) != 1 || w.Days[1].Steps[0] != (Slot{"Travel", 0, 5, false}) || len(w.Days[2].Steps) != 3 {
		t.Fatal(w)
	}
	f.addRule(Rule{Date: "2027-01-04"}, "applied")
	if len(f.week().Days[0].Steps) != 0 {
		t.Fatal("ignored parent day off")
	}
}

func TestCalendarRevalidatesSelection(t *testing.T) {
	f := monday(t)
	event := selection("a", f.now+60000, f.now+180000, false)
	moved := event
	moved.Start += 60000
	f.source(moved)
	f.choose(event, "Swim", "stale")
	f.source()
	f.choose(event, "Swim", "stale")
	f.source(event)
	f.choose(event, "Swim", "applied")
	other := selection("b", event.Start, event.End, false)
	f.source(other)
	f.choose(other, "Overlap", "invalid")
	f.source(moved)
	f.choose(moved, "Read", "applied")
	if len(f.calendar().Saved) != 1 || len(f.week().Days[0].Steps) != 1 {
		t.Fatal("duplicate")
	}
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		return nil, errors.New("token expired")
	}, false)
	f.choose(event, "Read", "unavailable")
	if c, err := f.s.Calendar(t.Context()); err == nil || len(c.Saved) != 1 {
		t.Fatal(c, err)
	}
	f.change(PlanChange{Action: "delete-calendar", Expected: 2, Event: CalendarEvent{Key: event.Key}}, "applied")
}
func TestCalendarRefreshCannotOverwriteNewerChanges(t *testing.T) {
	f := monday(t)
	f.morning()
	event := selection("d", f.now+65*60000, f.now+85*60000, false)
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		f.addRule(Rule{Date: "2027-01-05"}, "applied")
		return []CalendarEvent{event}, nil
	}, false)
	f.choose(event, "Leave", "stale")
	f.now += 71 * 60000
	f.source(event)
	f.choose(event, "Leave", "active")
	if len(f.calendar().Saved) != 0 || f.snapshot().Current.Plan.Name != "Get dressed" {
		t.Fatal("interrupted timer")
	}
}
