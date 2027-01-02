package routinemcp

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const planActor = "Planner test"

type planClient struct {
	*mcp.ClientSession
	path string
}

func openPlanner(t *testing.T) planClient {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clock.db")
	store, err := routine.Open(path, func() time.Time { return time.Date(2027, 1, 3, 22, 0, 0, 0, time.UTC) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	info := &mcp.Implementation{Name: "planner-test", Version: "1"}
	server := mcp.NewServer(info, nil)
	registerPlanner(server, store, planActor)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client, err := mcp.NewClient(info, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return planClient{ClientSession: client, path: path}
}

func (c planClient) invoke(t *testing.T, tool, input string) *mcp.CallToolResult {
	t.Helper()
	result, err := c.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: json.RawMessage(input)})
	if err != nil {
		t.Fatal(tool, err)
	}
	return result
}
func (c planClient) check(t *testing.T, tool, input, want string) {
	t.Helper()
	result := c.invoke(t, tool, input)
	if result.IsError {
		t.Fatalf("%s rejected %s: %+v", tool, input, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || !strings.Contains(string(data), want) {
		t.Fatalf("%s got %s (%v), want %s", tool, data, err, want)
	}
}

const morning = `{"action":"save","expected":0,"name":"School","steps":[{"name":"Get dressed","minutes":15},{"name":"Breakfast","minutes":20},{"name":"Brush teeth","minutes":2}]}`
const weekdays = `{"action":"save","expected":1,"index":-1,"template":"School","mask":31,"end_minute":465,"skip_holidays":true}`

func TestPlannerRoundTrip(t *testing.T) {
	c := openPlanner(t)
	c.check(t, "routine_week", "{}", `"revision":0`)
	c.check(t, "routine_template", morning, `"status":"applied"`)
	c.check(t, "routine_schedule", weekdays, `"status":"applied"`)
	c.check(t, "routine_template", morning, `"status":"stale"`)
	c.check(t, "routine_week", "{}", `"start_minute":428`)
	c.check(t, "routine_week", "{}", `"index":0`)
	c.check(t, "routine_schedule", `{"expected":2,"action":"save","index":-1,"date":"2027-01-04","template":""}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"date":"2027-01-04","holiday":"","school_break":"","steps":[]`)
	c.check(t, "routine_schedule", `{"expected":3,"action":"save","index":1,"date":"2027-01-04","template":"School","end_minute":465}`, `"status":"applied"`)
	c.check(t, "routine_schedule", `{"expected":4,"action":"delete","index":1}`, `"status":"applied"`)
	c.check(t, "routine_template", `{"expected":5,"action":"delete","name":"School"}`, `"status":"invalid"`)
	c.check(t, "routine_schedule", `{"expected":5,"action":"delete","index":0}`, `"status":"applied"`)
	c.check(t, "routine_template", `{"expected":6,"action":"delete","name":"School"}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"revision":7`)
	db, err := sql.Open("sqlite3", c.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM routine_plans WHERE actor=?", planActor).Scan(&n); err != nil || n != 7 {
		t.Fatal("expected fixed actor on all edits", n, err)
	}
}

func TestPlannerContract(t *testing.T) {
	c := openPlanner(t)
	listed, err := c.ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != 5 {
		t.Fatalf("expected five planner tools: %v %+v", err, listed)
	}
	for _, tool := range listed.Tools {
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != (tool.Name == "routine_week") {
			t.Fatal(tool.Name, "incorrect read-only annotation")
		}
		if tool.Name == "routine_school" && (tool.Annotations.OpenWorldHint == nil || !*tool.Annotations.OpenWorldHint || !strings.Contains(tool.Description, "AISHK")) {
			t.Fatal("school refresh must describe its external source")
		}
		if tool.Name == "routine_week" {
			continue
		}
		var schema struct{ Required []string }
		b, err := json.Marshal(tool.InputSchema)
		if err != nil || json.Unmarshal(b, &schema) != nil || !strings.Contains(","+strings.Join(schema.Required, ",")+",", ",expected,") {
			t.Fatalf("%s missing revision requirement %s", tool.Name, b)
		}
	}
	for _, bad := range []struct{ name, arguments string }{
		{"routine_template", strings.Replace(morning, `"expected":0,`, "", 1)},
		{"routine_template", strings.Replace(morning, "{", `{"actor":"someone",`, 1)},
		{"routine_schedule", `{"expected":0,"action":"delete"}`},
		{"routine_schedule", `{"expected":0,"index":-1,"action":"save","date":"2027-01-04"}`},
		{"routine_schedule", `{"expected":0,"index":-1,"action":"oops"}`},
	} {
		if !c.invoke(t, bad.name, bad.arguments).IsError {
			t.Error("accepted", bad)
		}
	}
	c.check(t, "routine_week", "{}", `"revision":0`)
}

type holidayTransport struct{}

func (holidayTransport) RoundTrip(*http.Request) (*http.Response, error) {
	const payload = `{"vcalendar":[{"x-wr-timezone":"Asia/Hong_Kong","vevent":[{"summary":"Test holiday","dtstart":["20270104",{"value":"DATE"}],"dtend":["20270105",{"value":"DATE"}]}]}]}`
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(payload))}, nil
}
func TestPlannerHolidayRefresh(t *testing.T) {
	previous := http.DefaultTransport
	http.DefaultTransport = holidayTransport{}
	t.Cleanup(func() { http.DefaultTransport = previous })
	c := openPlanner(t)
	c.check(t, "routine_template", morning, `"status":"applied"`)
	c.check(t, "routine_schedule", weekdays, `"status":"applied"`)
	c.check(t, "routine_holidays", `{"expected":2}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"holiday":"Test holiday","school_break":"","steps":[]`)
}

func TestPlannerSchoolRule(t *testing.T) {
	c := openPlanner(t)
	c.check(t, "routine_week", "{}", `"school_count":0`)
	c.check(t, "routine_template", morning, `"status":"applied"`)
	c.check(t, "routine_schedule", `{"action":"save","expected":1,"index":-1,"template":"School","mask":31,"end_minute":465,"skip_school":true}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"skip_holidays":false,"skip_school":true`)
	c.check(t, "routine_schedule", `{"action":"save","expected":2,"index":0,"template":"School","mask":31,"end_minute":465}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"skip_holidays":false,"skip_school":false`)
	for _, args := range []string{
		`{"action":"save","expected":3,"index":-1,"template":"","date":"2027-01-25","skip_school":true}`,
		`{"action":"delete","expected":3,"index":0,"skip_school":true}`,
	} {
		if !c.invoke(t, "routine_schedule", args).IsError {
			t.Fatal("accepted school setting on a date or deletion")
		}
	}
	c.check(t, "routine_week", "{}", `"revision":3`)
}

func TestUntimedStoriesMCP(t *testing.T) {
	c := openPlanner(t)
	c.check(t, "routine_template", `{"action":"save","expected":0,"name":"Bedtime","steps":[{"name":"Get dressed","minutes":5},{"name":"Stories","minutes":0}]}`, `"status":"applied"`)
	c.check(t, "routine_schedule", `{"action":"save","expected":1,"index":-1,"template":"Bedtime","mask":127,"end_minute":1160}`, `"status":"applied"`)
	c.check(t, "routine_week", "{}", `"minutes":0`)
	c.check(t, "routine_week", "{}", `"untimed":true`)
	c.check(t, "routine_week", "{}", `"start_minute":1160`)
}
