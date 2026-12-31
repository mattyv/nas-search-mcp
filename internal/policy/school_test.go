package policy

import "testing"

func TestSchoolRoutineDay(t *testing.T) {
	cases := []struct {
		name                                           string
		weekday, mask                                  int
		holiday, skipHolidays, schoolBreak, skipSchool bool
		want                                           bool
	}{
		{"ordinary Monday", 0, 1, false, true, false, true, true},
		{"school break only", 0, 1, false, true, true, true, false},
		{"keep school breaks", 0, 1, false, true, true, false, true},
		{"holiday only", 0, 1, true, true, false, true, false},
		{"keep holidays", 0, 1, true, false, false, true, true},
		{"both dates skip school", 0, 1, true, false, true, true, false},
		{"both dates skip holiday", 0, 1, true, true, true, false, false},
		{"both dates skip neither", 0, 1, true, false, true, false, true},
		{"both dates skip both", 0, 1, true, true, true, true, false},
		{"Sunday enabled", 6, 64, false, false, false, false, true},
		{"Sunday disabled", 6, 31, false, false, false, false, false},
		{"bad weekday", 7, 127, false, false, false, false, false},
		{"bad mask", 0, 129, false, false, false, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SchoolRoutineDay(c.weekday, c.mask, c.holiday, c.skipHolidays, c.schoolBreak, c.skipSchool)
			if got != c.want {
				t.Fatalf("got %t want %t", got, c.want)
			}
		})
	}
}
