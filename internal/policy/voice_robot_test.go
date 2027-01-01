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

func TestRobotMapWords(t *testing.T) {
	if RobotPermission(true, "clear vacuum no-go zones", "vacuum_edit_map", "") != "confirm" {
		t.Error("no-go zone request lost")
	}
	for _, text := range []string{"no vacuum", "no go start the robot", "no do not clear vacuum no-go zones"} {
		if RobotPermission(true, text, "vacuum_edit_map", "") != "deny" {
			t.Error(text)
		}
	}
}
