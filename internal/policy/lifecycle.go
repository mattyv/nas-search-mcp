package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// PauseMillis retains the full distance between signed millisecond timestamps.
func PauseMillis(now, deadline int64) uint64 {
	return clock.Companion_Default___.PauseMillis(dafny.IntOfInt64(now), dafny.IntOfInt64(deadline)).Uint64()
}

// ResumeDeadline returns now if the duration is nonpositive or the result would overflow.
func ResumeDeadline(now, remaining int64) int64 {
	return clock.Companion_Default___.ResumeDeadline(dafny.IntOfInt64(now), dafny.IntOfInt64(remaining)).Int64()
}

// ExpiryAction returns the shared code for not due (0), complete (1) or advance (2).
func ExpiryAction(now, deadline int64, hasQueued bool) int {
	return clock.Companion_Default___.ExpiryAction(dafny.IntOfInt64(now), dafny.IntOfInt64(deadline), hasQueued).Int()
}

// ShouldChime checks eligibility. The caller must consume a timer expiry only once.
func ShouldChime(enabled, quiet bool, now, deadline int64) bool {
	return clock.Companion_Default___.ShouldChime(enabled, quiet, dafny.IntOfInt64(now), dafny.IntOfInt64(deadline))
}

// Quiet takes local minutes since midnight, after time-zone conversion.
func Quiet(minute, start, stop int) bool {
	return clock.Companion_Default___.Quiet(dafny.IntOf(minute), dafny.IntOf(start), dafny.IntOf(stop))
}
