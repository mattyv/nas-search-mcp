package policy

import (
	"math"
	"testing"
)

func TestRoutineWrite(t *testing.T) {
	cases := []struct {
		expected, current int64
		running           bool
		choice            string
		replay, identical bool
		want              string
	}{
		{0, 0, false, "start", false, false, "applied"},
		{1, 1, true, "start", false, false, "conflict"},
		{1, 1, true, "replace", false, false, "applied"},
		{1, 1, true, "queue", false, false, "applied"},
		{1, 2, true, "replace", false, false, "stale"},
		{1, 2, true, "queue", true, true, "replay"},
		{1, 2, true, "queue", true, false, "reused"},
		{1, 1, false, "replace", false, false, "invalid"},
		{1, 1, false, "queue", false, false, "invalid"},
		{1, 2, true, "cancel", false, false, "invalid"},
		{-1, 0, false, "start", false, false, "invalid"},
		{0, -1, false, "start", false, false, "invalid"},
		{math.MaxInt64, math.MaxInt64, false, "start", false, false, "invalid"},
		{0, math.MaxInt64, false, "start", true, true, "replay"},
	}
	for _, c := range cases {
		got := RoutineWrite(c.expected, c.current, c.running, c.choice, c.replay, c.identical)
		if got != c.want {
			t.Errorf("%+v got %q", c, got)
		}
	}
}

func TestRoutineEnd(t *testing.T) {
	cases := []struct{ start, duration, deadline, want int64 }{
		{0, 1, 0, 1},
		{1000, 0, 1001, 1001},
		{1000, 1, 1001, 0},
		{1000, 0, 1000, 0},
		{1000, 0, 999, 0},
		{1000, 0, 0, 0},
		{1000, -1, 0, 0},
		{-1, 0, 1000, 0},
		{math.MaxInt64 - 1, 1, 0, math.MaxInt64},
		{math.MaxInt64 - 1, 2, 0, 0},
	}
	for _, c := range cases {
		if got := RoutineEnd(c.start, c.duration, c.deadline); got != c.want {
			t.Errorf("%+v got %d", c, got)
		}
	}
}
