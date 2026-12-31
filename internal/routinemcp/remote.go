package routinemcp

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// PlannerHandler is intended to be served only on a private Unix socket.
func PlannerHandler(store *routine.Store) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "routine-clock-planner", Version: "1"}, nil)
	p := plannerTools{store: store, actor: "clock-mcp"}
	registerPlannerCore(server, p.week, p.template, p.schedule)
	t := timers{store: store, actor: p.actor, key: []byte(rand.Text())}
	registerTimerCore(server, t.read, t.write)
	registerAdjustment(server, t.adjust)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	mux := http.NewServeMux()
	mux.Handle(Path, transport)
	return mux
}

// RegisterRemotePlanner proxies the planner tools to the clock's private socket.
func RegisterRemotePlanner(server *mcp.Server, socket string, allowed func(context.Context) bool) {
	p := remotePlanner{socket: socket, allowed: allowed, permission: "planner"}
	registerPlannerCore(server, p.week, p.template, p.schedule)
}

type remotePlanner struct {
	permission string
	socket     string
	allowed    func(context.Context) bool
}

func (p remotePlanner) week(ctx context.Context, _ *mcp.CallToolRequest, in struct{}) (*mcp.CallToolResult, weekReply, error) {
	var out weekReply
	result, err := p.call(ctx, "routine_week", in, &out)
	return result, out, err
}
func (p remotePlanner) template(ctx context.Context, _ *mcp.CallToolRequest, in templateInput) (*mcp.CallToolResult, planReply, error) {
	var out planReply
	result, err := p.call(ctx, "routine_template", in, &out)
	return result, out, err
}
func (p remotePlanner) schedule(ctx context.Context, _ *mcp.CallToolRequest, in scheduleInput) (*mcp.CallToolResult, planReply, error) {
	var out planReply
	result, err := p.call(ctx, "routine_schedule", in, &out)
	return result, out, err
}
func (p remotePlanner) call(ctx context.Context, name string, in, out any) (*mcp.CallToolResult, error) {
	if p.allowed == nil || !p.allowed(ctx) {
		return nil, errors.New("Reconnect NAS and approve clock " + p.permission + " access")
	}
	// Bound both the full exchange and individual HTTP requests, including
	// SDK cleanup requests that may outlive the incoming context.
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", p.socket)
	}}
	defer transport.CloseIdleConnections()
	client := mcp.NewClient(&mcp.Implementation{Name: "nas-clock-planner", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: "http://clock" + Path, HTTPClient: &http.Client{Transport: transport, Timeout: 4 * time.Second}, DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		return nil, errors.New("clock planner unavailable")
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: in})
	if err != nil {
		return nil, errors.New("clock planner unavailable")
	}
	if result.IsError {
		return nil, errors.New("clock planner rejected the request")
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || json.Unmarshal(data, out) != nil {
		return nil, errors.New("clock planner returned an invalid response")
	}
	return nil, nil
}

func RegisterRemoteTimers(server *mcp.Server, socket string, allowed func(context.Context) bool) {
	p := remotePlanner{socket: socket, allowed: allowed, permission: "timer"}
	registerTimerCore(server, forwardTimer[struct{}](p, "routine_state"), forwardTimer[timerInput](p, "routine_timer"))
	registerAdjustment(server, forwardTimer[adjustInput](p, "routine_adjust"))
}

func forwardTimer[T any](p remotePlanner, name string) mcp.ToolHandlerFor[T, timerReply] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in T) (*mcp.CallToolResult, timerReply, error) {
		var out timerReply
		result, err := p.call(ctx, name, in, &out)
		return result, out, err
	}
}
