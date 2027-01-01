package policy

import "testing"

func TestRobotVoiceBoundary(t *testing.T) {
	if VoiceVacuum(true, "vacuum_start", "", 0, "resume the vacuum") != "start" {
		t.Error("resume rejected")
	}
	for _, text := range []string{"don't start the vacuum", "start the oven"} {
		if RobotPermission(true, text, "vacuum_control", "start") != "deny" {
			t.Error(text)
		}
	}
	if RobotPending(true, true, true, 30001) || RobotPending(true, false, true, 500) || !RobotPending(true, true, true, 29999) {
		t.Error("confirmation boundary")
	}
}
