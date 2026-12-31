package routinemcp

import (
	"context"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type adjustInput struct {
	ID       string `json:"id" jsonschema:"New unique command ID. Retry only an identical request with this ID."`
	Revision int64  `json:"revision" jsonschema:"Current revision from routine_state, not the weekly planner revision."`
	Action   string `json:"action" jsonschema:"extend or cancel"`
	Minutes  int64  `json:"minutes,omitempty" jsonschema:"Extra whole minutes for extend only. Omit for cancel."`
}

func registerAdjustment(server *mcp.Server, handler mcp.ToolHandlerFor[adjustInput, timerReply]) {
	local, mutating := false, true
	mcp.AddTool(server, &mcp.Tool{Name: "routine_adjust", Description: "Read routine_state first. Extend a running duration timer by minutes or cancel just the current one-off timer. Cancellation advances the queue or resumes the schedule. Never retry stale changes without review. Weekly rules are unchanged.", Annotations: &mcp.ToolAnnotations{DestructiveHint: &mutating, OpenWorldHint: &local}}, handler)
}

func (t timers) adjust(ctx context.Context, _ *mcp.CallToolRequest, in adjustInput) (*mcp.CallToolResult, timerReply, error) {
	cmd := routine.Command{ID: in.ID, Expected: in.Revision, Device: "clock-mcp", Actor: t.actor, Choice: in.Action}
	switch {
	case in.Action == "extend" && policy.RoutineMinutes(in.Minutes):
		cmd.Plan.Duration = in.Minutes * time.Minute.Milliseconds()
	case in.Action == "cancel" && in.Minutes == 0:
	default:
		return nil, timerReply{Status: "invalid"}, nil
	}
	return reply(t.store.Adjust(ctx, cmd))
}
