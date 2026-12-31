package policy

import (
	schedule "github.com/mattyv/nas-search-mcp/generated/core/RoutineSchedule"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// RoutinePriority identifies the source of an interval. The core compares priorities.
type RoutinePriority int64

const (
	Weekday RoutinePriority = iota + 1
	Weekend
	PublicHoliday
	SchoolHoliday
	CustomWeek
	SpecificDate
	Intervention
)

// RoutineInterval uses a positive activity ID and a half-open Unix millisecond range.
type RoutineInterval struct {
	ID, Start, End int64
	Priority       RoutinePriority
}

// RoutineSegment retains the original activity and deadline even when clipped.
// A zero Source marks idle time.
type RoutineSegment struct {
	Start, End int64
	Source     RoutineInterval
}

// ResolveSchedule covers [start, end). Invalid inputs yield false and no segments.
func ResolveSchedule(entries []RoutineInterval, start, end int64) ([]RoutineSegment, bool) {
	ok, parts := schedule.Companion_Default___.Resolve(scheduleInput(entries), dafny.IntOfInt64(start), dafny.IntOfInt64(end))
	return scheduleOutput(parts), ok
}

// Only this boundary translates the generated sequence and datatype encodings.
func scheduleInput(entries []RoutineInterval) dafny.Sequence {
	values := make([]any, len(entries))
	for i, e := range entries {
		values[i] = schedule.Companion_Entry_.Create_Entry_(
			dafny.IntOfInt64(e.ID), dafny.IntOfInt64(e.Start),
			dafny.IntOfInt64(e.End), dafny.IntOfInt64(int64(e.Priority)))
	}
	return dafny.SeqOf(values...)
}

func scheduleOutput(parts dafny.Sequence) []RoutineSegment {
	result := make([]RoutineSegment, parts.Cardinality())
	for i := range result {
		p := parts.Select(uint32(i)).(schedule.Segment)
		result[i] = RoutineSegment{p.Dtor_begin().Int64(), p.Dtor_finish().Int64(), scheduleSource(p.Dtor_choice())}
	}
	return result
}

func scheduleSource(choice schedule.Choice) RoutineInterval {
	if choice.Is_Idle() {
		return RoutineInterval{}
	}
	e := choice.Dtor_source()
	return RoutineInterval{e.Dtor_id().Int64(), e.Dtor_begin().Int64(), e.Dtor_finish().Int64(), RoutinePriority(e.Dtor_priority().Int64())}
}
