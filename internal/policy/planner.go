package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// PrepareRoutine works backwards from departure and returns start minutes in activity order.
func PrepareRoutine(endMinute int, durations []int) ([]int, bool) {
	ok, starts := core.Companion_Default___.PrepareRoutine(dafny.IntOf(endMinute), intSeq(durations))
	return prepMinutes(starts), ok
}

// RoutineDay treats Monday as bit zero and Sunday as bit six.
func RoutineDay(weekday, mask int, holiday, skipHolidays bool) bool {
	return core.Companion_Default___.RoutineDay(dafny.IntOf(weekday), dafny.IntOf(mask), holiday, skipHolidays)
}

// PlanRevision checks that a matching revision can advance without overflow.
func PlanRevision(expected, current int64) bool {
	return core.Companion_Default___.PlanRevision(dafny.IntOfInt64(expected), dafny.IntOfInt64(current))
}

// PlanActivation protects live manual activities and changed scheduled activities.
func PlanActivation(current, scheduled, same bool) string {
	result := core.Companion_Default___.PlanActivation(current, scheduled, same)
	return dafny.SequenceVerbatimString(result, false)
}

// Decode the generated sequence at the Go boundary.
func prepMinutes(starts dafny.Sequence) []int {
	minutes := make([]int, starts.Cardinality())
	for i := range minutes {
		minutes[i] = starts.Select(uint32(i)).(dafny.Int).Int()
	}
	return minutes
}

// PrepareDisplayRoutine includes display-only intervals in the resolved day.
func PrepareDisplayRoutine(end int, lengths []int) ([]int, []int, bool) {
	ok, starts, ends := core.Companion_Default___.PrepareDisplayRoutine(dafny.IntOf(end), intSeq(lengths))
	return prepMinutes(starts), prepMinutes(ends), ok
}

func ValidDisplayTemplate(lengths []int) bool {
	return core.Companion_Default___.ValidDisplayTemplate(intSeq(lengths))
}
