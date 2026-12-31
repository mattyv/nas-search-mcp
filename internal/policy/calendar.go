package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	schedule "github.com/mattyv/nas-search-mcp/generated/core/RoutineSchedule"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// CalendarSlice clips a Unix millisecond interval to the day beginning at
// the supplied local midnight. Invalid and empty slices return (0, 0).
func CalendarSlice(start, end, day int64) (int, int) {
	from, to := core.Companion_Default___.CalendarSlice(
		dafny.IntOfInt64(start), dafny.IntOfInt64(end), dafny.IntOfInt64(day))
	return from.Int(), to.Int()
}

// CalendarCandidate checks whether an event overlaps the import window.
// All timestamps are Unix milliseconds.
func CalendarCandidate(start, end, now, until int64, allDay bool) bool {
	return core.Companion_Default___.CalendarCandidate(
		dafny.IntOfInt64(start), dafny.IntOfInt64(end),
		dafny.IntOfInt64(now), dafny.IntOfInt64(until), allDay)
}

func CalendarPriority(allDay bool) RoutinePriority {
	return RoutinePriority(schedule.Companion_Default___.CalendarPriority(allDay).Int64())
}
