package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// InSlot includes the start instant and excludes the end instant.
func InSlot(now, start, end int64) bool {
	return clock.Companion_Default___.InSlot(dafny.IntOfInt64(now), dafny.IntOfInt64(start), dafny.IntOfInt64(end))
}

// ValidSlot checks chronological order and the end of the cached schedule.
func ValidSlot(previousEnd, start, end, until int64) bool {
	return clock.Companion_Default___.ValidSlot(
		dafny.IntOfInt64(previousEnd), dafny.IntOfInt64(start),
		dafny.IntOfInt64(end), dafny.IntOfInt64(until))
}
