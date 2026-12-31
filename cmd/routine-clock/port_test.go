package main

import (
	"os"
	"testing"
)

func TestLoopbackPort(t *testing.T) {
	for _, tc := range []struct {
		value string
		demo  bool
		want  string
	}{
		{"", false, "127.0.0.1:8085"}, {"0", false, "127.0.0.1:0"}, {"9085", false, "127.0.0.1:9085"}, {"8085", true, "127.0.0.1:0"}, {"0.0.0.0:80", false, ""}, {"-1", false, ""}, {"65536", false, ""},
	} {
		t.Setenv("ROUTINE_PORT", tc.value)
		got, err := loopbackAddress(tc.demo, os.Getenv("ROUTINE_PORT"))
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("%q got %q %v", tc.value, got, err)
		}
	}
}
