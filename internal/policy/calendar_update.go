package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// CalendarTracked checks the saved event's exclusive end before refreshing.
func CalendarTracked(follow bool, end, now int64) bool {
	return core.Companion_Default___.CalendarTracked(follow, dafny.IntOfInt64(end), dafny.IntOfInt64(now))
}

// CalendarUpdate classifies a refresh as keep, review, remove or move.
func CalendarUpdate(follow, live, found, cancelled, sameKind, sameTimes, eligible bool) string {
	action := core.Companion_Default___.CalendarUpdate(follow, live, found, cancelled, sameKind, sameTimes, eligible)
	return dafny.SequenceVerbatimString(action, false)
}
