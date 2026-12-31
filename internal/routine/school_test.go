package routine

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func schoolFixture(t *testing.T) *fixture {
	f := monday(t)
	f.save(Template{"Morning", []Step{{"Dress", 15}}})
	f.addRule(Rule{Template: "Morning", End: 465, Mask: 31, SkipSchool: true}, "applied")
	f.s.fetchSchool = func(context.Context) (map[string]string, error) {
		return map[string]string{"2027-01-04": "AISHK break", "2027-01-05": "AISHK break"}, nil
	}
	return f
}
func TestSchoolBreakIsIndependent(t *testing.T) {
	f := schoolFixture(t)
	f.addRule(Rule{Template: "Morning", End: 510, Mask: 31, SkipHolidays: true}, "applied")
	f.s.fetchHolidays = func(context.Context) (map[string]string, error) {
		return map[string]string{"2027-01-05": "Public", "2027-01-06": "Public"}, nil
	}
	f.change(PlanChange{Action: "holidays", Expected: 3}, "applied")
	f.change(PlanChange{Action: "school", Expected: 4}, "applied")
	f.s.Close()
	f.open()
	w := f.week()
	if w.SchoolCount != 2 || w.HolidayCount != 2 || w.Days[1].SchoolBreak == "" || w.Days[1].Holiday == "" {
		t.Fatal(w)
	}
	for i, want := range []int{1, 0, 1, 2, 2, 0, 0} {
		if len(w.Days[i].Steps) != want {
			t.Fatal(w.Days[i])
		}
	}
	if w.Days[0].Steps[0].End != 510 || w.Days[2].Steps[0].End != 465 {
		t.Fatal(w)
	}
	f.addRule(Rule{Template: "Morning", Date: "2027-01-04", End: 465, SkipSchool: true}, "invalid")
}
func TestSchoolBreakPreservesParentEditsAndOfflineWeek(t *testing.T) {
	f := schoolFixture(t)
	f.addRule(Rule{Template: "Morning", End: 480, Date: "2027-01-04"}, "applied")
	f.change(PlanChange{Action: "school", Expected: 3}, "applied")
	w := f.week()
	if len(w.Days[0].Steps) != 1 || w.Days[0].Steps[0].End != 480 || len(f.offline().Slots) != 4 {
		t.Fatal(w)
	}
	f.s.fetchSchool = func(context.Context) (map[string]string, error) { return nil, errors.New("changed calendar") }
	f.change(PlanChange{Action: "school", Expected: 4}, "unavailable")
	if !reflect.DeepEqual(w, f.week()) {
		t.Fatal("refresh erased previous data")
	}
}
func TestSchoolRefreshCannotInterruptOrOverwrite(t *testing.T) {
	f := schoolFixture(t)
	f.now += 95 * 60000
	f.change(PlanChange{Action: "school", Expected: 2}, "active")
	if f.week().SchoolCount != 0 || f.snapshot().Current == nil {
		t.Fatal("school replaced active timer")
	}
	f.s.fetchSchool = func(context.Context) (map[string]string, error) {
		f.addRule(Rule{Date: "2027-01-05"}, "applied")
		return map[string]string{"2027-01-05": "Holiday"}, nil
	}
	f.change(PlanChange{Action: "school", Expected: 2}, "stale")
	if f.week().SchoolCount != 0 || len(f.week().Rules) != 2 {
		t.Fatal("overwrote parent change")
	}
}
