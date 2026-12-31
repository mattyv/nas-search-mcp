package policy

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestClockLifecycle(t *testing.T) {
	file, err := os.Open("testdata/lifecycle.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() {
		t.Fatal("missing lifecycle header")
	}
	count := 0
	for lines.Scan() {
		v := readLifecycle(t, lines.Text())
		t.Run(v.name, func(t *testing.T) {
			quiet := Quiet(v.minute, v.start, v.stop)
			got := lifecycleResult{
				paused:  PauseMillis(v.now, v.deadline),
				resumed: ResumeDeadline(v.now, v.remaining),
				action:  ExpiryAction(v.now, v.deadline, v.queued),
				chime:   ShouldChime(v.enabled, quiet, v.now, v.deadline),
				quiet:   quiet,
			}
			if got != v.want {
				t.Fatalf("got %+v, want %+v", got, v.want)
			}
		})
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no lifecycle examples")
	}
}

type lifecycleResult struct {
	paused       uint64
	resumed      int64
	action       int
	chime, quiet bool
}

type lifecycleExample struct {
	name                     string
	now, deadline, remaining int64
	queued, enabled          bool
	minute, start, stop      int
	want                     lifecycleResult
}

// Keep the shared fixture field order in one place.
func readLifecycle(t *testing.T, line string) (v lifecycleExample) {
	t.Helper()
	_, err := fmt.Sscan(line, &v.name, &v.now, &v.deadline, &v.remaining, &v.queued, &v.enabled,
		&v.minute, &v.start, &v.stop, &v.want.paused, &v.want.resumed, &v.want.action, &v.want.chime, &v.want.quiet)
	if err != nil {
		t.Fatal(line, err)
	}
	return
}
