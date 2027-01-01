package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

func RobotRoute(text, name string, rooms, shortcuts []string) (string, int) {
	rules := core.Companion_Default___
	words := voiceWords(text)
	room := false
	for _, title := range rooms {
		if rules.RoomRequest(words, voiceWords(title)) {
			room = true
			break
		}
	}
	var ids []int
	for i, title := range shortcuts {
		if rules.MatchedShortcut(words, voiceWords(title)) {
			ids = append(ids, i+1)
		}
	}
	route := rules.RobotRoute(words, voiceWords(name), room, len(ids) > 0)
	return dafny.SequenceVerbatimString(route, false), VacuumUniqueID(ids) - 1
}

func AllowedImplicitRobot(tool, action string) bool {
	return core.Companion_Default___.AllowedImplicitRobot(str(tool), str(action))
}
