package policy

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestClockCacheTime(t *testing.T) {
	file, err := os.Open("testdata/cache_time.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() || lines.Text() != "savedBoot boot received elapsed server wall until expected" {
		t.Fatal("missing or invalid cache time header")
	}
	count := 0
	for lines.Scan() {
		checkCacheTimeExample(t, lines.Text())
		count++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 20 {
		t.Fatalf("got %d cache time examples, want 20", count)
	}
}

// The Android client reads these columns in the same order.
func checkCacheTimeExample(t *testing.T, line string) {
	t.Helper()
	var savedBoot, boot, received, elapsed, server, wall, until, want int64
	if _, err := fmt.Sscan(line, &savedBoot, &boot, &received, &elapsed, &server, &wall, &until, &want); err != nil {
		t.Fatal(line, err)
	}
	if got := CacheTime(savedBoot, boot, received, elapsed, server, wall, until); got != want {
		t.Errorf("CacheTime %s got %d, want %d", line, got, want)
	}
}
