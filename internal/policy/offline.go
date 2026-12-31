package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// OfflineAction returns discard (0), wait (1), review (2) or send (3) for a local timer.
func OfflineAction(now, deadline, expected, current int64, running, confirmed, online bool) int {
	return clock.Companion_Default___.OfflineAction(
		dafny.IntOfInt64(now), dafny.IntOfInt64(deadline),
		dafny.IntOfInt64(expected), dafny.IntOfInt64(current),
		running, confirmed, online).Int()
}
