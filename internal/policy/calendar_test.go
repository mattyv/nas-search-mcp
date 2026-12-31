package policy

import "testing"

const (
	minuteMS   int64 = 60_000
	dayMS            = 1440 * minuteMS
	hkMidnight       = 16 * 60 * minuteMS // 16:00 UTC
)

func TestCalendarSlice(t *testing.T) {
	d, m := hkMidnight, minuteMS
	for _, tc := range []struct {
		name            string
		start, end, day int64
		from, to        int
	}{
		{"crosses into day", d - m, d + 5*m, d, 0, 5},
		{"crosses out of day", d + 1439*m, d + dayMS + m, d, 1439, 1440},
		{"spans whole day", d - m, d + dayMS + m, d, 0, 1440},
		{"within day", d + m, d + 4*m, d, 1, 4},
		{"ends at midnight", d - m, d, d, 0, 0},
		{"starts next day", d + dayMS, d + dayMS + m, d, 0, 0},
		{"negative start", -m, d + m, d, 0, 0},
		{"negative day", 0, m, -m, 0, 0},
		{"empty", d + m, d + m, d, 0, 0},
		{"reversed", d + 2*m, d + m, d, 0, 0},
		{"partial start", d + 1, d + m, d, 0, 0},
		{"partial end", d, d + m + 1, d, 0, 0},
		{"partial day", d, d + m, d + 1, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to := CalendarSlice(tc.start, tc.end, tc.day)
			if from != tc.from || to != tc.to {
				t.Fatalf("got [%d,%d), want [%d,%d)", from, to, tc.from, tc.to)
			}
		})
	}
}

func TestCalendarCandidate(t *testing.T) {
	d, m := hkMidnight, minuteMS
	for _, tc := range []struct {
		name                   string
		start, end, now, until int64
		allDay, want           bool
	}{
		{"still running", d, d + m, d + m - 1, d + dayMS, false, true},
		{"expired", d, d + m, d + m, d + dayMS, false, false},
		{"starts at horizon", d + m, d + 2*m, d, d + m, false, false},
		{"empty window", d, d + m, d, d, false, false},
		{"negative now", d, d + m, -1, d + m, false, false},
		{"partial start", d + 1, d + m, d, d + m, false, false},
		{"partial end", d, d + m - 1, d, d + m, false, false},
		{"31 Hong Kong days", d, d + 31*dayMS, d, d + 1, true, true},
		{"over 31 days", d, d + 31*dayMS + m, d, d + m, false, false},
		{"UTC midnight", 0, dayMS, d, d + m, true, false},
		{"late all day start", d + m, d + dayMS, d, d + dayMS, true, false},
		{"early all day end", d, d + dayMS - m, d, d + m, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := CalendarCandidate(tc.start, tc.end, tc.now, tc.until, tc.allDay); got != tc.want {
				t.Fatalf("got %t, want %t", got, tc.want)
			}
		})
	}
}

func TestCalendarPriority(t *testing.T) {
	if CalendarPriority(true) != SchoolHoliday || CalendarPriority(false) != CustomWeek {
		t.Fatal("day off and timed import must fall between weekly and explicit date rules")
	}
}
