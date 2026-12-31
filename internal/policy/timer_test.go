package policy

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestClockCommands(t *testing.T) {
	file, err := os.Open("testdata/commands.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() {
		t.Fatal("missing command header")
	}
	count := 0
	for lines.Scan() {
		c := readCommand(t, lines.Text())
		t.Run(c.name, func(t *testing.T) {
			got := ApplyTimer(c.timer, c.command)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
			replay := ApplyTimer(got.State, c.command)
			if !reflect.DeepEqual(replay.State, got.State) {
				t.Fatalf("replay changed state: %+v", replay)
			}
		})
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no clock commands")
	}
}

type commandExample struct {
	name    string
	timer   TimerState
	command TimerCommand
	want    TimerDecision
}

// Only the reader knows the shared fixture columns and list separator.
func readCommand(t *testing.T, line string) (c commandExample) {
	t.Helper()
	var history, steps, after string
	a, b, cmd := &c.timer, &c.want.State, &c.command
	_, err := fmt.Sscan(line, &c.name, &a.Activity, &a.Started, &a.Ends, &a.Revision, &history,
		&cmd.Now, &cmd.ID, &cmd.Expected, &cmd.Kind, &cmd.Target, &cmd.Amount, &cmd.Confirmed, &cmd.Cutoff, &steps,
		&c.want.Status, &c.want.Offer, &b.Activity, &b.Started, &b.Ends, &b.Revision, &after)
	if err != nil {
		t.Fatal(line, err)
	}
	a.Applied, cmd.Minima, b.Applied = readNumbers(t, history), readNumbers(t, steps), readNumbers(t, after)
	return
}

func readNumbers(t *testing.T, field string) []int64 {
	t.Helper()
	var result []int64
	if field == "-" {
		return result
	}
	for _, item := range strings.Split(field, ",") {
		value, err := strconv.ParseInt(item, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, value)
	}
	return result
}
