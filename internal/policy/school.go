package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

// SchoolRoutineDay applies school breaks independently of public holidays.
func SchoolRoutineDay(weekday, mask int, holiday, skipHolidays, schoolBreak, skipSchool bool) bool {
	return core.Companion_Default___.SchoolRoutineDay(
		dafny.IntOf(weekday), dafny.IntOf(mask), holiday, skipHolidays, schoolBreak, skipSchool)
}
