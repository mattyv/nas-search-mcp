package policy

import (
	clock "github.com/mattyv/nas-search-mcp/generated/core/RoutineClock"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// Countdown uses signed Unix milliseconds. The difference can span all 64 bits.
func Countdown(now, deadline int64) (remainingMillis, displayMinutes uint64) {
	rules := clock.Companion_Default___
	remaining := rules.RemainingMillis(dafny.IntOfInt64(now), dafny.IntOfInt64(deadline))
	return remaining.Uint64(), rules.DisplayMinutes(remaining).Uint64()
}

// MayStart checks a proposed manual start against the current revision.
func MayStart(running, confirmed bool, expected, current int64) bool {
	return clock.Companion_Default___.MayStart(running, confirmed, dafny.IntOfInt64(expected), dafny.IntOfInt64(current))
}
