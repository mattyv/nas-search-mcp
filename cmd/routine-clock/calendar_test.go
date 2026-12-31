package main

import (
	"context"
	"encoding/json"
	"github.com/mattyv/nas-search-mcp/internal/googleevents"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGoogleConfiguration(t *testing.T) {
	t.Setenv("ROUTINE_GOOGLE_ACCESS_TOKEN", "test-access")
	t.Setenv("ROUTINE_GOOGLE_CALENDAR_ID", "")
	now := time.Date(2027, 1, 3, 17, 0, 0, 0, time.UTC)
	open := func() *routine.Store {
		s, err := routine.Open(filepath.Join(t.TempDir(), "demo.db"), func() time.Time { return now })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	calls := 0
	list := func(_ context.Context, token, id string, start, end time.Time) ([]googleevents.Event, error) {
		calls++
		if token != "test-access" || id != "chosen" || start.UTC().Hour() != 16 || end.Sub(start) != 7*24*time.Hour {
			t.Fatal("wrong calendar or date bounds")
		}
		return []googleevents.Event{{Key: strings.Repeat("a", 64), Title: "Private sample", Start: start.Add(8 * time.Hour), End: start.Add(9 * time.Hour)}}, nil
	}
	read := func(demo bool) routine.Calendar {
		s := open()
		configureCalendar(s, demo, list)
		c, err := s.Calendar(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if read(false).Enabled || calls != 0 {
		t.Fatal("partial config enabled access")
	}
	t.Setenv("ROUTINE_GOOGLE_CALENDAR_ID", "chosen")
	if c := read(true); !c.Demo || len(c.Events) < 2 || calls != 0 {
		t.Fatal("demo should only use fictional events")
	}
	if c := read(false); !c.Enabled || c.Demo || len(c.Events) != 1 || c.Events[0].Title != "Private sample" || calls != 1 {
		t.Fatal(c)
	}
}

func TestCalendarMCPSelection(t *testing.T) {
	s, origin := demoClient(t)
	list := func() routine.Calendar {
		result, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "routine_calendar", Arguments: map[string]any{}})
		if err != nil || result.IsError {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(result.StructuredContent)
		var page routine.Calendar
		if json.Unmarshal(raw, &page) != nil || !page.Demo || len(page.Events) < 2 {
			t.Fatal(string(raw))
		}
		return page
	}
	page := list()
	event := page.Events[0]
	if event.AllDay {
		t.Fatal("first sample should have a time")
	}
	args := map[string]any{"action": "save", "expected": page.Revision, "key": event.Key, "start_ms": event.Start, "end_ms": event.End, "label": "Practice"}
	clockCall(t, s, "routine_import", args, "applied")
	if saved := list().Saved; len(saved) != 1 || saved[0].Title != "" || saved[0].Label != "Practice" {
		t.Fatal(saved)
	}
	res, err := http.Get(origin + "/planner")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	clockCall(t, s, "routine_import", map[string]any{"action": "delete", "expected": 1, "key": event.Key}, "applied")
	if len(list().Saved) != 0 {
		t.Fatal("import still present")
	}
}
func TestCalendarMCPFollow(t *testing.T) {
	s, _ := demoClient(t)
	result, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "routine_calendar", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(result.StructuredContent)
	var page routine.Calendar
	if json.Unmarshal(raw, &page) != nil || len(page.Events) == 0 {
		t.Fatal(string(raw))
	}
	e := page.Events[0]
	clockCall(t, s, "routine_import", map[string]any{"action": "save", "expected": 0, "key": e.Key, "start_ms": e.Start, "end_ms": e.End, "label": "Swim", "follow": true}, "applied")
	clockCall(t, s, "routine_import", map[string]any{"action": "refresh", "expected": 1}, "unchanged")
	clockCall(t, s, "routine_import", map[string]any{"action": "freeze", "key": e.Key, "expected": 1}, "applied")
}
