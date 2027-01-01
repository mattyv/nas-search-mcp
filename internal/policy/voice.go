package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
)

func VoiceProvider(name string) bool { return core.Companion_Default___.VoiceProvider(str(name)) }
func VoiceFallback(primary string, enabled, failed bool) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.VoiceFallback(str(primary), enabled, failed), false)
}
func VoiceAction(action, name string, minutes int64, current string) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.VoiceAction(str(action), str(name), dafny.IntOfInt64(minutes), str(current)), false)
}

func ProtectPlannedSteps(device string) bool {
	return core.Companion_Default___.ProtectPlannedSteps(str(device))
}
