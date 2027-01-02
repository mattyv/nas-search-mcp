package policy

import (
	"math"
	"slices"
	"testing"
)

func TestPrepareRoutine(t *testing.T) {
	cases := []struct {
		end         int
		steps, want []int
	}{
		{465, []int{15, 20, 2}, []int{428, 443, 463}},
		{1, []int{1}, []int{0}},
		{1440, []int{1440}, []int{0}},
		{12, []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}},
		{465, nil, nil},
		{0, []int{1}, nil},
		{1441, []int{1}, nil},
		{465, []int{20, 0, 2}, nil},
		{465, []int{20, -1, 2}, nil},
		{36, []int{15, 20, 2}, nil},
		{13, []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, nil},
		{1440, []int{math.MaxInt, 1}, nil},
	}
	for _, c := range cases {
		starts, ok := PrepareRoutine(c.end, c.steps)
		if ok != (c.want != nil) || !slices.Equal(starts, c.want) {
			t.Errorf("end %d steps %v got %v, %t want %v", c.end, c.steps, starts, ok, c.want)
		}
	}
}

func TestRoutineDay(t *testing.T) {
	for day := 0; day < 7; day++ {
		for mask := 1; mask <= 127; mask++ {
			member := mask&(1<<day) != 0
			if RoutineDay(day, mask, false, true) != member || RoutineDay(day, mask, true, false) != member || RoutineDay(day, mask, true, true) {
				t.Fatalf("unexpected membership for day %d mask %d", day, mask)
			}
		}
	}
	for _, c := range []struct{ day, mask int }{{-1, 127}, {7, 127}, {0, 0}, {0, 129}, {0, -1}} {
		if RoutineDay(c.day, c.mask, false, false) {
			t.Errorf("accepted invalid %+v", c)
		}
	}
}

func TestPlanRevision(t *testing.T) {
	for _, c := range []struct {
		expected, current int64
		want              bool
	}{
		{0, 0, true}, {4, 5, false}, {5, 4, false}, {-1, -1, false}, {math.MaxInt64 - 1, math.MaxInt64 - 1, true}, {math.MaxInt64, math.MaxInt64, false},
	} {
		if PlanRevision(c.expected, c.current) != c.want {
			t.Errorf("incorrect revision decision %+v", c)
		}
	}
}

func TestPlanActivation(t *testing.T) {
	for _, c := range []struct {
		current, scheduled, same bool
		want                     string
	}{
		{false, false, false, "apply"}, {false, true, false, "apply"},
		{true, false, false, "manual"}, {true, false, true, "manual"},
		{true, true, false, "active"}, {true, true, true, "apply"},
	} {
		if got := PlanActivation(c.current, c.scheduled, c.same); got != c.want {
			t.Errorf("%+v got %q", c, got)
		}
	}
}

func TestDisplayRoutine(t *testing.T) {
	for _, c := range []struct {
		end                 int
		steps, starts, ends []int
	}{
		{1160, []int{5, 5, 0}, []int{1150, 1155, 1160}, []int{1155, 1160, 1165}},
		{1160, []int{5, 0, 5}, []int{1145, 1150, 1155}, []int{1150, 1155, 1160}},
		{1430, []int{0, 0}, []int{1430, 1435}, []int{1435, 1440}},
		{465, []int{15, 20, 2}, []int{428, 443, 463}, []int{443, 463, 465}},
		{1436, []int{5, 0}, nil, nil},
		{4, []int{5, 0}, nil, nil},
		{-1, []int{0}, nil, nil},
		{math.MaxInt, []int{0}, nil, nil},
	} {
		starts, ends, ok := PrepareDisplayRoutine(c.end, c.steps)
		if ok != (c.starts != nil) || !slices.Equal(starts, c.starts) || !slices.Equal(ends, c.ends) {
			t.Errorf("end %d steps %v got %v %v %t", c.end, c.steps, starts, ends, ok)
		}
	}
	for _, c := range []struct {
		steps []int
		want  bool
	}{
		{[]int{0}, true}, {[]int{1435, 0}, true}, {[]int{1436, 0}, false},
		{[]int{-1}, false}, {nil, false}, {make([]int, 13), false},
	} {
		if ValidDisplayTemplate(c.steps) != c.want {
			t.Errorf("template %v", c.steps)
		}
	}
}
