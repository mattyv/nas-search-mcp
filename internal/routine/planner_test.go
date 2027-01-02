package routine

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func monday(t *testing.T) *fixture {
	f := setup(t)
	f.now = time.Date(2027, 1, 4, 6, 0, 0, 0, time.FixedZone("HKT", 28800)).UnixMilli()
	return f
}
func (f *fixture) week() Week {
	f.t.Helper()
	w, err := f.s.Planner(context.Background())
	if err != nil {
		f.t.Fatal(err)
	}
	return w
}
func (f *fixture) change(c PlanChange, want string) {
	f.t.Helper()
	c.Actor = "Parent"
	status, err := f.s.ChangePlan(context.Background(), c)
	if err != nil || status != want {
		f.t.Fatalf("change %+v got %s %v, expected %s", c, status, err, want)
	}
}
func (f *fixture) save(t Template) {
	f.t.Helper()
	f.change(PlanChange{Action: "template", Template: t, Expected: f.week().Revision}, "applied")
}
func (f *fixture) addRule(r Rule, want string) {
	f.t.Helper()
	f.change(PlanChange{Action: "rule", Index: -1, Rule: r, Expected: f.week().Revision}, want)
}
func (f *fixture) morning() {
	f.t.Helper()
	f.save(Template{"School", []Step{{"Get dressed", 15}, {"Breakfast", 20}, {"Brush teeth", 2}}})
	f.addRule(Rule{Template: "School", Mask: 31, End: 467, SkipHolidays: true}, "applied")
}
func TestWeekUsesLocalDatesAndPersists(t *testing.T) {
	f := monday(t)
	f.morning()
	f.s.Close()
	f.open()
	w := f.week()
	if len(w.Days) != 7 || w.Days[0].Date != "2027-01-04" || w.Days[6].Date != "2027-01-10" {
		t.Fatal(w)
	}
	expected := []Slot{{"Get dressed", 430, 445, false}, {"Breakfast", 445, 465, false}, {"Brush teeth", 465, 467, false}}
	for i, day := range w.Days {
		if i < 5 && !reflect.DeepEqual(day.Steps, expected) {
			t.Fatal(day)
		}
		if i >= 5 && len(day.Steps) != 0 {
			t.Fatal(day)
		}
	}
	f.save(Template{"School", []Step{{"Breakfast", 15}}})
	if got := f.week().Days[2].Steps; len(got) != 1 || got[0].Start != 452 {
		t.Fatal(got)
	}
}
func TestDatedOverlapAndDayOff(t *testing.T) {
	f := monday(t)
	f.morning()
	f.save(Template{"Trip", []Step{{"Pack", 5}}})
	f.addRule(Rule{Date: "2027-01-04", End: 440, Template: "Trip"}, "applied")
	f.addRule(Rule{Date: "2027-01-05"}, "applied")
	w := f.week()
	if len(w.Days[1].Steps) != 0 || len(w.Days[2].Steps) != 3 {
		t.Fatal(w.Days)
	}
	if got := w.Days[0].Steps; len(got) != 5 || got[1] != (Slot{"Pack", 435, 440, false}) || got[2] != (Slot{"Get dressed", 440, 445, false}) {
		t.Fatal(got)
	}
	f.change(PlanChange{Action: "delete-rule", Index: 1, Expected: w.Revision}, "applied")
	if len(f.week().Days[0].Steps) != 3 {
		t.Fatal("base template changed")
	}
}
func TestPlannerRejectsAmbiguousOrStaleChanges(t *testing.T) {
	f := monday(t)
	f.morning()
	original := f.week()
	f.addRule(Rule{Template: "School", Mask: 1, End: 460}, "invalid")
	f.addRule(Rule{Template: "Unknown", Mask: 1, End: 10}, "invalid")
	f.addRule(Rule{Template: "School", Date: "2027-02-30", End: 460}, "invalid")
	f.addRule(Rule{Template: "School", Mask: 127, End: 12}, "invalid")
	f.change(PlanChange{Action: "delete-template", Expected: original.Revision, Template: Template{Name: "School"}}, "invalid")
	f.change(PlanChange{Action: "delete-rule", Index: 0, Expected: 0}, "stale")
	if !reflect.DeepEqual(f.week(), original) {
		t.Fatal("rejected writes leaked")
	}
}
func TestScheduleDrivesClockAndProtectsManualChanges(t *testing.T) {
	f := monday(t)
	f.morning()
	idle := f.snapshot()
	f.now += 70 * 60000
	s := f.snapshot()
	if s.Current == nil || s.Current.Plan.Name != "Get dressed" || s.Current.Ends != f.now+15*60000 || len(s.Queue) == 0 || s.Queue[0].Name != "Breakfast" {
		t.Fatal(s)
	}
	if s.Revision <= idle.Revision || f.snapshot().Revision != s.Revision {
		t.Fatal("unstable schedule revision")
	}
	f.apply(command("start", idle.Revision, "start"), "stale")
	f.apply(command("start", s.Revision, "start"), "conflict")
	f.change(PlanChange{Action: "delete-rule", Index: 0, Expected: f.week().Revision}, "active")
	play := command("play", s.Revision, "replace")
	play.Plan = Plan{Name: "Play", Duration: 3 * 60000}
	f.apply(play, "applied")
	f.now += 4 * 60000
	resumed := f.snapshot()
	if resumed.Current == nil || resumed.Current.Plan.Name != "Get dressed" || resumed.Current.Ends != s.Current.Ends {
		t.Fatal(resumed)
	}
	f.now += 32 * 60000
	if x := f.snapshot(); x.Current == nil || x.Current.Plan.Name != "Brush teeth" {
		t.Fatal(x)
	}
	f.now += 60000
	if f.snapshot().Current != nil {
		t.Fatal("expired activity replayed")
	}
}
func TestQueueDuringScheduleAndRestart(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 71 * 60000
	s := f.snapshot()
	play := command("extra", s.Revision, "queue")
	play.Plan = Plan{Name: "Play", Duration: 3 * 60000}
	f.apply(play, "applied")
	f.s.Close()
	f.open()
	f.now += 15 * 60000
	if got := f.snapshot(); got.Current == nil || got.Current.Plan.Name != "Play" {
		t.Fatal(got)
	}
	f.now += 3 * 60000
	if got := f.snapshot(); got.Current == nil || got.Current.Plan.Name != "Breakfast" || got.Current.Ends != f.now+16*60000 {
		t.Fatal(got)
	}
}
func TestHolidayRefreshPreservesManualExceptions(t *testing.T) {
	f := monday(t)
	f.morning()
	f.addRule(Rule{Date: "2027-01-04", Template: "School", End: 510}, "applied")
	f.s.fetchHolidays = func(context.Context) (map[string]string, error) {
		return map[string]string{"2027-01-04": "Example", "2027-01-05": "Other"}, nil
	}
	f.change(PlanChange{Action: "holidays", Expected: f.week().Revision}, "applied")
	w := f.week()
	if w.HolidayCount != 2 || w.Days[0].Holiday != "Example" || len(w.Days[0].Steps) != 3 || w.Days[0].Steps[0].Start != 473 || len(w.Days[1].Steps) != 0 {
		t.Fatal(w)
	}
	f.s.fetchHolidays = func(context.Context) (map[string]string, error) { return nil, errors.New("offline") }
	f.change(PlanChange{Action: "holidays", Expected: w.Revision}, "unavailable")
	if !reflect.DeepEqual(w, f.week()) {
		t.Fatal("lost holiday cache")
	}
}

func TestRefreshChecksRevisionAfterDownloading(t *testing.T) {
	f := monday(t)
	f.morning()
	rev := f.week().Revision
	f.s.fetchHolidays = func(context.Context) (map[string]string, error) {
		f.addRule(Rule{Date: "2027-01-05"}, "applied")
		return map[string]string{"2027-01-04": "Example"}, nil
	}
	f.change(PlanChange{Action: "holidays", Expected: rev}, "stale")
	w := f.week()
	if w.Revision != rev+1 || w.HolidayCount != 0 || len(w.Days[1].Steps) != 0 {
		t.Fatal(w)
	}
}

func TestPlanWriteFailureRollsBackActivation(t *testing.T) {
	f := monday(t)
	f.save(Template{"Morning", []Step{{"Breakfast", 15}}})
	before := f.snapshot()
	_, err := f.s.db.Exec("CREATE TRIGGER stop_save BEFORE INSERT ON routine_plans BEGIN SELECT RAISE(ABORT, 'test abort'); END")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.s.ChangePlan(context.Background(), PlanChange{Actor: "Parent", Action: "rule", Index: -1, Expected: 1, Rule: Rule{Template: "Morning", Mask: 1, End: 370}})
	if err == nil {
		t.Fatal("write should fail")
	}
	if after := f.snapshot(); !reflect.DeepEqual(before, after) || f.week().Revision != 1 {
		t.Fatal(after)
	}
}

func TestMidnightBoundary(t *testing.T) {
	f := monday(t)
	f.save(Template{"Night", []Step{{"Read", 10}}})
	f.addRule(Rule{Template: "Night", Mask: 1, End: 1440}, "applied")
	f.now += (18*60 - 1) * 60000
	if s := f.snapshot(); s.Current == nil || s.Current.Ends != f.now+60000 {
		t.Fatal(s)
	}
	f.now += 60000
	if f.snapshot().Current != nil {
		t.Fatal("yesterday's step still active")
	}
}
