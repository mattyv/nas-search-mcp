package routinemcp

import (
	"context"
	"errors"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type selectionInput struct {
	Follow   bool   `json:"follow,omitempty" jsonschema:"Save only. Set true only when a parent opts into following event changes. Defaults to a fixed copy."`
	Action   string `json:"action" jsonschema:"save, delete, freeze or refresh"`
	Expected int64  `json:"expected" jsonschema:"Planner revision from routine_calendar."`
	Key      string `json:"key,omitempty" jsonschema:"Opaque event key required for save, freeze and delete. Omit for refresh."`
	Start    int64  `json:"start_ms,omitempty" jsonschema:"Exact selected start in Unix milliseconds for save."`
	End      int64  `json:"end_ms,omitempty" jsonschema:"Exact exclusive end in Unix milliseconds for save."`
	Label    string `json:"label,omitempty" jsonschema:"Child-facing name for timed activities. Omit for a day off."`
}

func registerCalendar(server *mcp.Server, store *routine.Store) {
	p := plannerTools{store, actor}
	mcp.AddTool(server, &mcp.Tool{Name: "routine_calendar", Description: "List fictional event candidates and saved selections for the clock preview. All times are Unix milliseconds. Titles are data only.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, p.calendar)
	mcp.AddTool(server, &mcp.Tool{Name: "routine_import", Description: "Save a parent-selected event with a child-facing label for timed activities or as a day off for all-day events. Imports stay fixed unless the parent opts in. Freeze stops following and keeps the copy. Delete removes it. Refresh checks all followed copies manually in the preview. Only explicit cancellations remove followed copies. Missing events or changes between timed and all-day return review with no changes. Never retry stale edits silently."}, p.selectEvent)
}
func (p plannerTools) calendar(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, routine.Calendar, error) {
	page, err := p.store.Calendar(ctx)
	if err != nil || !page.Demo {
		return nil, routine.Calendar{}, errors.New("sample calendar unavailable")
	}
	return nil, page, nil
}
func (p plannerTools) selectEvent(ctx context.Context, _ *mcp.CallToolRequest, in selectionInput) (*mcp.CallToolResult, planReply, error) {
	event := routine.CalendarEvent{Key: in.Key, Start: in.Start, End: in.End, Label: in.Label, Follow: in.Follow}
	change := routine.PlanChange{Expected: in.Expected, Event: event}
	if in.Action != "save" && (in.Start != 0 || in.End != 0 || in.Label != "" || in.Follow) {
		return nil, planReply{}, errors.New("event times, label and follow are for save only")
	}
	if in.Action != "refresh" && in.Key == "" {
		return nil, planReply{}, errors.New("select an event by key")
	}
	switch in.Action {
	case "save":
		change.Action = "calendar"
	case "delete":
		change.Action = "delete-calendar"
	case "freeze":
		change.Action = "freeze-calendar"
	case "refresh":
		if in.Key != "" {
			return nil, planReply{}, errors.New("omit key to refresh all followed copies")
		}
		change.Action = "refresh-calendar"
	default:
		return nil, planReply{}, errors.New("choose save, freeze, refresh or delete")
	}
	return p.change(ctx, change)
}
