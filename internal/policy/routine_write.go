package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// RoutineWrite checks a receipt before considering the current revision and activity.
func RoutineWrite(expected, current int64, running bool, choice string, replay, identical bool) string {
	status := core.Companion_Default___.RoutineWrite(
		dafny.IntOfInt64(expected), dafny.IntOfInt64(current), running, str(choice), replay, identical)
	return dafny.SequenceVerbatimString(status, false)
}

// RoutineEnd returns the end time in Unix milliseconds or zero for an invalid interval.
func RoutineEnd(start, duration, deadline int64) int64 {
	return core.Companion_Default___.RoutineEnd(
		dafny.IntOfInt64(start), dafny.IntOfInt64(duration), dafny.IntOfInt64(deadline)).Int64()
}

func RoutineMinutes(minutes int64) bool {
	return core.Companion_Default___.RoutineMinutes(dafny.IntOfInt64(minutes))
}
func RoutineQueueFits(count int) bool {
	return core.Companion_Default___.RoutineQueueFits(dafny.IntOf(count))
}
