package policy

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestClockOfflineSlots(t *testing.T) {
	file, err := os.Open("testdata/slots.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() || lines.Text() != "now previousEnd start end until inSlot validSlot" {
		t.Fatal("missing or invalid slot header")
	}
	count := 0
	for lines.Scan() {
		checkSlotExample(t, lines.Text())
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 14 {
		t.Fatalf("got %d slot examples, want 14", count)
	}
}

// The tablet reads the same Unix millisecond inputs and expected decisions.
func checkSlotExample(t *testing.T, line string) {
	t.Helper()
	var now, previousEnd, start, end, until int64
	var inside, valid bool
	if _, err := fmt.Sscan(line, &now, &previousEnd, &start, &end, &until, &inside, &valid); err != nil {
		t.Fatal(line, err)
	}
	if got := InSlot(now, start, end); got != inside {
		t.Errorf("InSlot %s got %t, want %t", line, got, inside)
	}
	if got := ValidSlot(previousEnd, start, end, until); got != valid {
		t.Errorf("ValidSlot %s got %t, want %t", line, got, valid)
	}
}
