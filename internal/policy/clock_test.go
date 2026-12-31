package policy

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestClockVectors(t *testing.T) {
	file, err := os.Open("testdata/clock.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() {
		t.Fatal("missing header")
	}
	count := 0
	for lines.Scan() {
		v := readClockVector(t, lines.Text())
		t.Run(v.name, func(t *testing.T) {
			left, minutes := Countdown(v.now, v.deadline)
			allowed := MayStart(v.running, v.confirmed, v.expected, v.current)
			if left != v.left || minutes != v.minutes || allowed != v.allowed {
				t.Errorf("got %d ms, %d min, start %t, want %d ms, %d min, start %t", left, minutes, allowed, v.left, v.minutes, v.allowed)
			}
		})
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no clock cases")
	}
}

type clockVector struct {
	name               string
	now, deadline      int64
	running, confirmed bool
	expected, current  int64
	left, minutes      uint64
	allowed            bool
}

// Shared fixture field order is confined to this reader.
func readClockVector(t *testing.T, line string) (v clockVector) {
	t.Helper()
	_, err := fmt.Sscan(line, &v.name, &v.now, &v.deadline, &v.running, &v.confirmed, &v.expected, &v.current, &v.left, &v.minutes, &v.allowed)
	if err != nil {
		t.Fatal(line, err)
	}
	return
}
