package policy

import (
	core "github.com/mattyv/nas-search-mcp/generated/core/Core"
	"github.com/mattyv/nas-search-mcp/generated/core/dafny"
	"strings"
	"unicode"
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

// Preserve words that disqualify a command, including negations and numbers.
func VoiceVacuum(enabled bool, action, name string, minutes int64, text string) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.VoiceVacuum(enabled, str(action), str(name), dafny.IntOfInt64(minutes), voiceWords(text)), false)
}

func voiceWords(text string) dafny.Sequence {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
	values := make([]interface{}, len(words))
	for i, w := range words {
		values[i] = str(w)
	}
	return dafny.SeqOf(values...)
}

func RobotMention(text string) bool { return core.Companion_Default___.RobotMention(voiceWords(text)) }
func RobotConfirm(text string) bool { return core.Companion_Default___.RobotConfirm(voiceWords(text)) }
func RobotPending(valid, sameScope, sameRevision bool, ms int64) bool {
	return core.Companion_Default___.RobotPending(valid, sameScope, sameRevision, dafny.IntOfInt64(ms))
}
func RobotPermission(enabled bool, text, tool, action string) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.RobotPermission(enabled, voiceWords(text), str(tool), str(action)), false)
}

func RobotBattery(text string) bool { return core.Companion_Default___.RobotBattery(voiceWords(text)) }

func VoiceModel(provider, codex, claude string) string {
	return dafny.SequenceVerbatimString(core.Companion_Default___.VoiceModel(str(provider), str(codex), str(claude)), false)
}

func VoiceUsesAPI(model string) bool { return core.Companion_Default___.VoiceUsesAPI(str(model)) }

func VoiceNeedsKey(enabled bool, primary string, fallback bool, claude string) bool {
	return core.Companion_Default___.VoiceNeedsKey(enabled, str(primary), fallback, str(claude))
}
