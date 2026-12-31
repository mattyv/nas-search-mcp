package policy

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestClockOffline(t *testing.T) {
	file, err := os.Open("testdata/offline.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() || lines.Text() != "now deadline expected current running confirmed online action" {
		t.Fatal("missing or invalid offline header")
	}
	count := 0
	for lines.Scan() {
		checkOfflineExample(t, lines.Text())
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 14 {
		t.Fatalf("got %d offline examples, want 14", count)
	}
}

// The Android adapter reads the same columns and expected action.
func checkOfflineExample(t *testing.T, line string) {
	t.Helper()
	var now, deadline, expected, current int64
	var running, confirmed, online bool
	var want int
	if _, err := fmt.Sscan(line, &now, &deadline, &expected, &current, &running, &confirmed, &online, &want); err != nil {
		t.Fatal(line, err)
	}
	if got := OfflineAction(now, deadline, expected, current, running, confirmed, online); got != want {
		t.Errorf("%s got %d, want %d", line, got, want)
	}
}
