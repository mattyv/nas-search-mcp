package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"testing"
)

func TestClockPlannerRegistration(t *testing.T) {
	for _, socket := range []string{"", "/planner-ipc/clock.sock"} {
		ctx := context.Background()
		info := &mcp.Implementation{Name: "gateway-test", Version: "1"}
		server := mcp.NewServer(info, nil)
		addClockPlanner(server, socket)
		a, b := mcp.NewInMemoryTransports()
		host, err := server.Connect(ctx, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer host.Close()
		client, err := mcp.NewClient(info, nil).Connect(ctx, b, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		list, err := client.ListTools(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if socket == "" {
			if len(list.Tools) != 0 {
				t.Fatal("planner enabled without socket")
			}
			continue
		}
		if len(list.Tools) != 3 {
			t.Fatalf("expected three planner tools, got %d", len(list.Tools))
		}
		result, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "routine_week", Arguments: struct{}{}})
		if err != nil || !result.IsError {
			t.Fatalf("missing grant should fail: %v", err)
		}
		if result.Content[0].(*mcp.TextContent).Text != "Reconnect NAS and approve clock planner access" {
			t.Fatal("expected consent request before connecting")
		}
	}
}
