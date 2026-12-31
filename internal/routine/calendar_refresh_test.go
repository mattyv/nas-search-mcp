package routine

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func (f *fixture) follow(e CalendarEvent, label string) {
	f.t.Helper()
	f.source(e)
	e.Follow = true
	f.choose(e, label, "applied")
}
func (f *fixture) refresh(want string) {
	f.t.Helper()
	f.change(PlanChange{Action: "refresh-calendar", Expected: f.week().Revision}, want)
}
func TestFollowMovesButKeepsLabelAndException(t *testing.T) {
	f := monday(t)
	f.morning()
	e := selection("a", f.now+60000, f.now+120000, false)
	f.follow(e, "Swim")
	fixed := selection("b", f.now+180000, f.now+240000, false)
	f.source(fixed)
	f.choose(fixed, "Read", "applied")
	f.addRule(Rule{Date: "2027-01-05"}, "applied")
	moved := selection("a", f.now+86400000, f.now+86520000, false)
	f.source(moved, CalendarEvent{Key: fixed.Key, Cancelled: true})
	f.refresh("applied")
	f.refresh("unchanged")
	got := f.calendar()
	if got.Revision != 6 || len(got.Saved) != 2 || got.Saved[0].Start != moved.Start || got.Saved[0].Label != "Swim" || got.Saved[0].Title != "" || !got.Saved[0].Follow || got.Saved[1].Start != fixed.Start || len(f.week().Days[1].Steps) != 0 {
		t.Fatal(got)
	}
	f.change(PlanChange{Actor: "Parent", Action: "freeze-calendar", Expected: 6, Event: CalendarEvent{Key: e.Key}}, "applied")
	if f.calendar().Saved[0].Follow {
		t.Fatal("still following")
	}
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		t.Fatal("fetched fixed copies")
		return nil, nil
	}, false)
	f.refresh("unchanged")
}
func TestFollowCancellationRequiresEvidence(t *testing.T) {
	f := monday(t)
	a := selection("a", f.now+60000, f.now+120000, false)
	b := selection("b", f.now+180000, f.now+240000, false)
	f.follow(a, "A")
	f.follow(b, "B")
	before := f.week()
	cancel := CalendarEvent{Key: a.Key, Cancelled: true}
	f.source(cancel)
	f.refresh("review")
	changed := b
	changed.AllDay = true
	f.source(cancel, changed)
	f.refresh("review")
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		return nil, errors.New("offline")
	}, false)
	f.refresh("unavailable")
	if !reflect.DeepEqual(before, f.week()) {
		t.Fatal("partial change")
	}
	f.source(cancel, b)
	f.refresh("applied")
	if saved := f.calendar().Saved; len(saved) != 1 || saved[0].Key != b.Key {
		t.Fatal(saved)
	}
}
func TestFollowProtectsLiveActivityAndConcurrentEdits(t *testing.T) {
	f := monday(t)
	e := selection("a", f.now+60000, f.now+240000, false)
	f.follow(e, "Swim")
	f.now += 120000
	f.source(CalendarEvent{Key: e.Key, Cancelled: true})
	f.refresh("active")
	if f.snapshot().Current.Plan.Name != "Swim" {
		t.Fatal("interrupted")
	}
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		f.addRule(Rule{Date: "2027-01-05"}, "applied")
		return []CalendarEvent{e}, nil
	}, false)
	f.refresh("stale")
	if f.week().Revision != 2 {
		t.Fatal("lost newer edit")
	}
	f.now += 240000
	f.refresh("unchanged")
}
func TestFollowOverlapRollsBack(t *testing.T) {
	f := monday(t)
	a := selection("a", f.now+60000, f.now+120000, false)
	b := selection("b", f.now+180000, f.now+240000, false)
	f.follow(a, "A")
	f.follow(b, "B")
	before := f.week()
	b.Start = a.Start
	f.source(a, b)
	f.refresh("invalid")
	if !reflect.DeepEqual(before, f.week()) {
		t.Fatal("overlap committed")
	}
}

func TestFollowWatch(t *testing.T) {
	f := monday(t)
	e := selection("a", f.now+60000, f.now+120000, false)
	f.follow(e, "Swim")
	e.End += 60000
	f.source(e)
	ticks := make(chan time.Time, 1)
	ticks <- time.UnixMilli(f.now)
	close(ticks)
	f.s.WatchCalendar(t.Context(), ticks)
	got := f.calendar()
	if got.LastCheck == "" || got.Revision != 2 || got.Saved[0].End != e.End {
		t.Fatal("automatic move missing", got)
	}
	var actor string
	if err := f.s.db.QueryRow("SELECT actor FROM routine_plans WHERE revision=2").Scan(&actor); err != nil || actor != "Calendar sync" {
		t.Fatal(actor, err)
	}
	f.s.SetCalendar(func(context.Context, time.Time, time.Time) ([]CalendarEvent, error) {
		t.Fatal("demo polled")
		return nil, nil
	}, true)
	demo := make(chan time.Time, 1)
	demo <- time.UnixMilli(f.now)
	close(demo)
	f.s.WatchCalendar(t.Context(), demo)
}
