package policy

import (
	"slices"
	"testing"
)

func TestResolveScheduleResumesAtCurrentTime(t *testing.T) {
	holiday := RoutineInterval{10, 0, 100, PublicHoliday}
	breakfast := RoutineInterval{11, 20, 60, SpecificDate}
	pause := RoutineInterval{12, 35, 45, Intervention}
	hidden := RoutineInterval{13, 21, 23, Weekday}
	entries := []RoutineInterval{holiday, breakfast, pause, hidden}
	original := slices.Clone(entries)
	want := []RoutineSegment{
		{-5, 0, RoutineInterval{}},
		{0, 20, holiday},
		{20, 35, breakfast},
		{35, 45, pause},
		{45, 60, breakfast},
		{60, 100, holiday},
		{100, 110, RoutineInterval{}},
	}
	assertSchedule(t, entries, -5, 110, want)
	if !slices.Equal(entries, original) {
		t.Fatal("changed the underlying template")
	}
	slices.Reverse(entries)
	assertSchedule(t, entries, -5, 110, want)
	assertSchedule(t, entries, 45, 50, []RoutineSegment{{45, 50, breakfast}})
}

func TestResolveSchedulePriority(t *testing.T) {
	levels := []RoutinePriority{Weekday, Weekend, PublicHoliday, SchoolHoliday, CustomWeek, SpecificDate, Intervention}
	var entries []RoutineInterval
	for i, level := range levels {
		winner := RoutineInterval{int64(i + 1), -10, 50, level}
		entries = append(entries, winner)
		assertSchedule(t, entries, 0, 30, []RoutineSegment{{0, 30, winner}})
	}
}

func TestResolveScheduleTouchingBoundaries(t *testing.T) {
	first := RoutineInterval{1, 0, 1, Weekday}
	second := RoutineInterval{2, 1, 2, Weekday}
	assertSchedule(t, []RoutineInterval{first, second}, 0, 2, []RoutineSegment{{0, 1, first}, {1, 2, second}})
	assertSchedule(t, nil, 0, 1, []RoutineSegment{{0, 1, RoutineInterval{}}})
}

func TestResolveScheduleRejectsInvalidInput(t *testing.T) {
	for _, example := range []struct {
		name       string
		start, end int64
		entries    []RoutineInterval
	}{
		{"empty window", 1, 1, nil},
		{"reversed window", 2, 1, nil},
		{"invalid ID", 0, 5, []RoutineInterval{{0, 1, 2, Weekday}}},
		{"empty activity", 0, 5, []RoutineInterval{{1, 1, 1, Weekend}}},
		{"reversed activity", 0, 5, []RoutineInterval{{1, 2, 1, Weekend}}},
		{"low priority", 0, 5, []RoutineInterval{{1, 1, 2, 0}}},
		{"high priority", 0, 5, []RoutineInterval{{1, 1, 2, 8}}},
		{"ambiguous overlap", 0, 5, []RoutineInterval{{1, 1, 3, Weekday}, {2, 2, 4, Weekday}}},
	} {
		t.Run(example.name, func(t *testing.T) {
			got, ok := ResolveSchedule(example.entries, example.start, example.end)
			if ok || len(got) != 0 {
				t.Fatalf("got %v, ok=%t, want rejection without a partial schedule", got, ok)
			}
		})
	}
}

func assertSchedule(t *testing.T, entries []RoutineInterval, start, end int64, want []RoutineSegment) {
	t.Helper()
	got, ok := ResolveSchedule(entries, start, end)
	if !ok || !slices.Equal(got, want) {
		t.Fatalf("got %v, ok=%t, want %v", got, ok, want)
	}
}
