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

func TestRemotePlannerRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock.db")
	store, err := routine.Open(path, func() time.Time { return time.Date(2027, 1, 3, 22, 0, 0, 0, time.UTC) })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	socket := filepath.Join(t.TempDir(), "planner.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: PlannerHandler(store)}
	go srv.Serve(listener)
	defer srv.Close()
	info := &mcp.Implementation{Name: "remote-test", Version: "1"}
	server := mcp.NewServer(info, nil)
	RegisterRemotePlanner(server, socket, func(context.Context) bool { return true })
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client, err := mcp.NewClient(info, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	c := planClient{ClientSession: client}
	listed, err := c.ListTools(t.Context(), nil)
	if err != nil || len(listed.Tools) != 3 {
		t.Fatalf("expected three tools: %+v %v", listed, err)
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
	db, err := sql.Open("sqlite3", path)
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
	defer ss.Close()
	client, err := mcp.NewClient(info, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	c := planClient{ClientSession: client}
	for _, call := range []struct{ name, args string }{{"routine_week", "{}"}, {"routine_template", morning}, {"routine_schedule", weekdays}} {
		result := c.invoke(t, call.name, call.args)
		data, err := json.Marshal(result.Content)
		if err != nil || !result.IsError || !strings.Contains(string(data), "Reconnect NAS and approve clock planner access") {
			t.Fatalf("%s: %s %v", call.name, data, err)
		}
	}
}
