package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// CacheTime estimates server time in milliseconds, returning -1 if the cache
// is expired or cannot be dated. Pass -1 for wall when automatic time is off.
func CacheTime(savedBoot, boot, received, elapsed, server, wall, until int64) int64 {
	return clock.Companion_Default___.CacheTime(
		dafny.IntOfInt64(savedBoot), dafny.IntOfInt64(boot),
		dafny.IntOfInt64(received), dafny.IntOfInt64(elapsed),
		dafny.IntOfInt64(server), dafny.IntOfInt64(wall), dafny.IntOfInt64(until)).Int64()
}
