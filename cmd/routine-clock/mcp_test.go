package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const demoKey = "only-for-the-disposable-test-service-123"

type clockAuth struct{}

func (clockAuth) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.Header.Set("Authorization", "Bearer "+demoKey)
	return http.DefaultTransport.RoundTrip(req)
}

func TestClockMCPAccess(t *testing.T) {
	for _, key := range []string{"", "short", demoKey} {
		t.Setenv("ROUTINE_DEMO_MCP_TOKEN", key)
		h, close, err := demoHandler("127.0.0.1:5555")
		if err != nil {
			t.Fatal(err)
		}
		defer close()
		for _, bad := range []string{"missing", "display", "duplicate", "browser", "foreign", "query", "oversize", "funnel"} {
			r := httptest.NewRequest("POST", "http://127.0.0.1:5555/mcp", strings.NewReader("{}"))
			r.Header.Set("Authorization", "Bearer "+key)
			switch bad {
			case "funnel":
				r.Header.Set("Tailscale-Funnel-Request", "true")
			case "missing":
				r.Header.Del("Authorization")
			case "display":
				r.Header.Set("Authorization", "Bearer local-preview-only")
			case "duplicate":
				r.Header.Add("Authorization", "Bearer other")
			case "browser":
				r.Header.Set("Origin", "http://127.0.0.1:5555")
			case "foreign":
				r.Host = "other"
			case "query":
				r.URL.RawQuery = "token=unused"
			case "oversize":
				r.ContentLength = 1024 * 1024
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			want := 401
			if len(key) < 32 {
				want = 404
			}
			if bad == "foreign" {
				want = 403
			}
			if key == demoKey && bad == "oversize" {
				want = 413
			}
			if w.Code != want {
				t.Fatalf("%s accepted %d", bad, w.Code)
			}
		}
	}
}

func demoClient(t *testing.T) (*mcp.ClientSession, string) {
	t.Helper()
	t.Setenv("ROUTINE_DEMO_MCP_TOKEN", demoKey)
	srv := httptest.NewUnstartedServer(nil)
	h, close, err := demoHandler(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(close)
	srv.Config.Handler = h
	srv.Start()
	t.Cleanup(srv.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "clock-test", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp", HTTPClient: &http.Client{Transport: clockAuth{}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session, srv.URL
}

type clockReply struct {
	routine.Result
	RemainingMinutes int
	Confirmation     string
}

func clockCall(t *testing.T, s *mcp.ClientSession, name string, args map[string]any, want string) clockReply {
	t.Helper()
	result, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil || result.IsError {
		t.Fatalf("%s: %v %+v", name, err, result)
	}
	data, err := json.Marshal(result.StructuredContent)
	var reply clockReply
	if err != nil || json.Unmarshal(data, &reply) != nil || reply.Status != want {
		t.Fatalf("want %s, got %s", want, data)
	}
	return reply
}

func TestClockMCPReviewAndRetry(t *testing.T) {
	s, _ := demoClient(t)
	read := func() clockReply { return clockCall(t, s, "routine_state", map[string]any{}, "ok") }
	if read().State.Current != nil {
		t.Fatal("expected fresh database")
	}
	args := map[string]any{"id": "one", "revision": 0, "name": "Departure", "minutes": 15, "choice": "start"}
	send := func(want string) clockReply { return clockCall(t, s, "routine_timer", args, want) }
	send("applied")
	send("replay")
	args["id"] = "two"
	args["name"] = "Play"
	send("stale")
	args["revision"] = 1
	args["choice"] = "replace"
	send("review_required")
	args["choice"] = "start"
	review := send("conflict")
	current := review.State.Current
	if review.RemainingMinutes != 15 || current == nil || current.Plan.Name != "Departure" || current.Actor != "MCP preview" || current.Ends-current.Started != 900000 || review.Confirmation == "" {
		t.Fatal(review)
	}
	args["choice"] = "replace"
	args["confirmation"] = review.Confirmation
	args["minutes"] = 30
	send("review_required")
	if read().State.Revision != 1 {
		t.Fatal("unreviewed change")
	}
	args["minutes"] = 15
	send("applied")
	send("replay")
	if read().State.Current.Plan.Name != "Play" {
		t.Fatal("replacement missing")
	}
}

func TestClockMCPStaleAndQueue(t *testing.T) {
	s, _ := demoClient(t)
	args := map[string]any{"id": "one", "revision": 0, "name": "Departure", "minutes": 15, "choice": "start"}
	send := func(want string) clockReply { return clockCall(t, s, "routine_timer", args, want) }
	send("applied")
	args["revision"] = 1
	args["id"] = "two"
	args["name"] = "Breakfast"
	first := send("conflict")
	args["id"] = "three"
	second := send("conflict")
	args["choice"] = "queue"
	args["confirmation"] = second.Confirmation
	queued := send("applied")
	if len(queued.State.Queue) != 1 || queued.State.Current.Plan.Name != "Departure" {
		t.Fatal(queued)
	}
	args["id"] = "two"
	args["confirmation"] = first.Confirmation
	args["choice"] = "replace"
	send("stale")
}
func TestClockMCPPlannerReachesTwoDisplays(t *testing.T) {
	s, origin := demoClient(t)
	clockCall(t, s, "routine_template", map[string]any{"action": "save", "expected": 0, "name": "Daily", "steps": []map[string]any{{"name": "Breakfast", "minutes": 1440}}}, "applied")
	clockCall(t, s, "routine_schedule", map[string]any{"action": "save", "expected": 1, "index": -1, "template": "Daily", "mask": 127, "end_minute": 1440}, "applied")
	page, err := http.Get(origin + "/planner")
	if err != nil {
		t.Fatal(err)
	}
	defer page.Body.Close()
	body, err := io.ReadAll(page.Body)
	if err != nil || !strings.Contains(string(body), "Breakfast") {
		t.Fatal("missing in parent planner")
	}
	first, second := &http.Client{}, &http.Client{}
	a, b := displayRead(t, first, origin), displayRead(t, second, origin)
	if a != b || a.Current.Name != "Breakfast" || a.Current.Ends <= 0 {
		t.Fatal(a, b)
	}
	args := map[string]any{"id": "play", "name": "Play", "minutes": 5, "revision": a.Revision, "choice": "start"}
	review := clockCall(t, s, "routine_timer", args, "conflict")
	args["choice"] = "replace"
	args["confirmation"] = review.Confirmation
	clockCall(t, s, "routine_timer", args, "applied")
	a, b = displayRead(t, first, origin), displayRead(t, second, origin)
	if a != b || a.Current.Name != "Play" || a.Revision <= review.State.Revision {
		t.Fatal(a, b)
	}
}

type displayReading struct {
	Revision int64
	Current  struct {
		Name string
		Ends int64 `json:"endsMs"`
	}
}

func displayRead(t *testing.T, client *http.Client, origin string) displayReading {
	t.Helper()
	req, err := http.NewRequest("GET", origin+"/v1/display", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer local-preview-only")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	var out displayReading
	if err != nil || json.Unmarshal(body, &out) != nil || strings.Contains(string(body), "MCP preview") {
		t.Fatal(string(body))
	}
	return out
}

func TestClockMCPOnlyInDemo(t *testing.T) {
	t.Setenv("ROUTINE_DEMO_MCP_TOKEN", demoKey)
	h, close, err := parentHandler(filepath.Join(t.TempDir(), "clock.db"), "https://example.test", []string{"parent@example.test"}, time.Now, "")
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	r := httptest.NewRequest("POST", "https://example.test/mcp", nil)
	r.Header.Set("Authorization", "Bearer "+demoKey)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestClockMCPDeadlineAndIsolation(t *testing.T) {
	a, _ := demoClient(t)
	b, _ := demoClient(t)
	end := time.Now().Add(15 * time.Minute).UnixMilli()
	args := map[string]any{"id": "one", "choice": "start", "revision": 0, "name": "Leave", "deadline_ms": end}
	for _, invalid := range []int64{-1, 1, 1441} {
		args["minutes"] = invalid
		clockCall(t, a, "routine_timer", args, "invalid")
	}
	delete(args, "minutes")
	for _, session := range []*mcp.ClientSession{a, b} {
		result := clockCall(t, session, "routine_timer", args, "applied")
		if result.State.Current.Ends != end {
			t.Fatal("deadline changed")
		}
	}
	args["revision"] = 1
	args["id"] = "two"
	args["name"] = "Play"
	review := clockCall(t, a, "routine_timer", args, "conflict")
	args["choice"] = "replace"
	args["confirmation"] = review.Confirmation
	clockCall(t, b, "routine_timer", args, "review_required")
}

func TestClockMCPSimultaneousRequests(t *testing.T) {
	session, _ := demoClient(t)
	results := make(chan string, 2)
	for _, id := range []string{"one", "two"} {
		go func() {
			args := map[string]any{"id": id, "choice": "start", "revision": 0, "name": "Test " + id, "minutes": 5}
			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "routine_timer", Arguments: args})
			if err != nil || result.IsError {
				results <- "failed"
				return
			}
			raw, _ := json.Marshal(result.StructuredContent)
			var reply clockReply
			if json.Unmarshal(raw, &reply) != nil {
				results <- "bad response"
				return
			}
			results <- reply.Status
		}()
	}
	counts := map[string]int{}
	for range 2 {
		counts[<-results]++
	}
	if counts["applied"] != 1 || counts["stale"] != 1 {
		t.Fatal(counts)
	}
}
