package routinemcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func openClockGateway(t *testing.T, timerConsent bool) (planClient, *routine.Store) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clock.db")
	store, err := routine.Open(path, func() time.Time { return time.Date(2027, 1, 3, 22, 0, 0, 0, time.UTC) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	socket := filepath.Join(t.TempDir(), "planner.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: PlannerHandler(store)}
	go srv.Serve(listener)
	t.Cleanup(func() { srv.Close() })
	info := &mcp.Implementation{Name: "remote-test", Version: "1"}
	server := mcp.NewServer(info, nil)
	RegisterRemotePlanner(server, socket, func(context.Context) bool { return true })
	RegisterRemoteTimers(server, socket, func(context.Context) bool { return timerConsent })
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	client, err := mcp.NewClient(info, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return planClient{ClientSession: client, path: path}, store
}

func TestRemotePlannerRoundTrip(t *testing.T) {
	c, _ := openClockGateway(t, true)
	listed, err := c.ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != 6 {
		t.Fatalf("expected six tools: %+v %v", listed, err)
	}
	const evening = `{"action":"save","expected":0,"name":"Evening","steps":[{"name":"Reading","minutes":30}]}`
	const nightly = `{"action":"save","expected":1,"index":-1,"template":"Evening","mask":127,"end_minute":1200}`
	c.check(t, "routine_week", "{}", `"revision":0`)
	c.check(t, "routine_template", evening, `"status":"applied"`)
	c.check(t, "routine_schedule", nightly, `"status":"applied"`)
	c.check(t, "routine_template", evening, `"status":"stale"`)
	week := c.invoke(t, "routine_week", "{}")
	encoded, err := json.Marshal(week.StructuredContent)
	if err != nil || strings.Count(string(encoded), `"start_minute":1170`) != 7 {
		t.Fatal("expected a 19:30 start on all seven days")
	}
	db, err := sql.Open("sqlite3", c.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM routine_plans WHERE actor=?", "clock-mcp").Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit actor: %d %v", n, err)
	}
}

func TestRemotePlannerRequiresAccess(t *testing.T) {
	info := &mcp.Implementation{Name: "remote-denied-test", Version: "1"}
	server := mcp.NewServer(info, nil)
	RegisterRemotePlanner(server, filepath.Join(t.TempDir(), "missing.sock"), func(context.Context) bool { return false })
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
	c := planClient{ClientSession: client}
	for _, call := range []struct{ name, args string }{{"routine_week", "{}"}, {"routine_template", morning}, {"routine_schedule", weekdays}} {
		result := c.invoke(t, call.name, call.args)
		data, err := json.Marshal(result.Content)
		if err != nil || !result.IsError || !strings.Contains(string(data), "Reconnect NAS and approve clock planner access") {
			t.Fatalf("%s: %s %v", call.name, data, err)
		}
	}
}

const tvStart = `{"id":"tv1","revision":0,"name":"TV time","minutes":20,"choice":"start"}`
const fiveMore = `{"id":"more","revision":1,"action":"extend","minutes":5}`
const cancelTimer = `{"id":"stop","revision":2,"action":"cancel"}`

func TestOneOffTimersOnLiveGateway(t *testing.T) {
	c, store := openClockGateway(t, true)
	c.check(t, "routine_state", "{}", `"status":"ok"`)
	c.check(t, "routine_timer", tvStart, `"remainingMinutes":20`)
	c.check(t, "routine_timer", tvStart, `"status":"replay"`)
	c.check(t, "routine_state", "{}", `"Actor":"clock-mcp"`)
	c.check(t, "routine_adjust", fiveMore, `"remainingMinutes":25`)
	c.check(t, "routine_adjust", fiveMore, `"status":"replay"`)
	c.check(t, "routine_adjust", `{"id":"old","revision":1,"action":"cancel"}`, `"status":"stale"`)
	w, err := store.Offline(t.Context())
	if err != nil || len(w.Slots) != 1 || w.Slots[0].End-w.Slots[0].Start != 1500000 {
		t.Fatalf("display snapshot: %+v %v", w, err)
	}
	c.check(t, "routine_adjust", cancelTimer, `"status":"applied"`)
	c.check(t, "routine_adjust", cancelTimer, `"status":"replay"`)
	c.check(t, "routine_state", "{}", `"Current":null`)
	c.check(t, "routine_week", "{}", `"revision":0`)
}

func TestOneOffDeparture(t *testing.T) {
	c, _ := openClockGateway(t, true)
	const departure = `{"id":"leave","revision":0,"name":"Leave home","finish_hk":"2027-01-04 08:15","choice":"start"}`
	c.check(t, "routine_timer", departure, `"remainingMinutes":135`)
	c.check(t, "routine_timer", `{"id":"x","revision":1,"name":"Play","minutes":10,"choice":"replace"}`, `"status":"review_required"`)
	c.check(t, "routine_timer", `{"id":"x","revision":1,"name":"Play","minutes":10,"choice":"start"}`, `"confirmation":`)
	c.check(t, "routine_state", "{}", `"Name":"Leave home"`)
}

func TestNoTimerConsent(t *testing.T) {
	c, _ := openClockGateway(t, false)
	for tool, args := range map[string]string{"routine_state": "{}", "routine_timer": tvStart, "routine_adjust": cancelTimer} {
		result := c.invoke(t, tool, args)
		if !result.IsError || !strings.Contains(result.Content[0].(*mcp.TextContent).Text, "approve clock timer access") {
			t.Fatal(tool, result)
		}
	}
	c.check(t, "routine_week", "{}", `"revision":0`)
}

func TestOneOffReviewSurvivesSeparateRequests(t *testing.T) {
	c, _ := openClockGateway(t, true)
	c.check(t, "routine_timer", tvStart, `"status":"applied"`)
	request := timerInput{ID: "read", Revision: 1, Name: "Reading", Minutes: 5, Choice: "start"}
	send := func() timerReply {
		t.Helper()
		input, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		result := c.invoke(t, "routine_timer", string(input))
		var out timerReply
		data, err := json.Marshal(result.StructuredContent)
		if err != nil || result.IsError || json.Unmarshal(data, &out) != nil {
			t.Fatal(result, err)
		}
		return out
	}
	review := send()
	if review.Status != "conflict" || review.Confirmation == "" {
		t.Fatal(review)
	}
	request.Choice = "queue"
	request.Confirmation = review.Confirmation
	request.Minutes = 10
	if send().Status != "review_required" {
		t.Fatal("changed duration bypassed review")
	}
	request.Minutes = 5
	if send().Status != "applied" {
		t.Fatal("review failed across socket sessions")
	}
	c.check(t, "routine_adjust", cancelTimer, `"Name":"Reading"`)
	c.check(t, "routine_state", "{}", `"remainingMinutes":5`)
}

func TestOneOffInvalidFieldsLeaveClockIdle(t *testing.T) {
	c, _ := openClockGateway(t, true)
	for _, input := range []string{
		`{"id":"a","revision":0,"name":"Leave home","finish_hk":"08:30","choice":"start"}`,
		`{"id":"b","revision":0,"name":"Leave home","finish_hk":"2027-01-04 08:15","minutes":2,"choice":"start"}`,
		`{"id":"c","revision":0,"name":"Leave home","finish_hk":"2027-01-04 08:15","deadline_ms":123,"choice":"start"}`,
	} {
		c.check(t, "routine_timer", input, `"status":"invalid"`)
	}
	c.check(t, "routine_adjust", `{"id":"bad","revision":0,"action":"cancel","minutes":5}`, `"status":"invalid"`)
	c.check(t, "routine_state", "{}", `"Revision":0`)
}

func TestUnresponsiveSocketReleasesClockWorker(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "silent.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	p := remotePlanner{socket: socket, allowed: func(context.Context) bool { return true }}
	_, err = p.call(ctx, "routine_state", struct{}{}, &timerReply{})
	if err == nil || ctx.Err() != nil {
		t.Fatalf("clock must fail before caller deadline: %v, %v", err, ctx.Err())
	}
}
