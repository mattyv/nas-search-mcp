package routinemcp

import (
	"context"
	"errors"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type plannerTools struct {
	store *routine.Store
	actor string
}

func registerPlanner(server *mcp.Server, store *routine.Store, actor string) {
	p := plannerTools{store, actor}
	registerPlannerCore(server, p.week, p.template, p.schedule)
	external := true
	refresh := &mcp.ToolAnnotations{DestructiveHint: &external, OpenWorldHint: &external}
	mcp.AddTool(server, &mcp.Tool{Name: "routine_holidays", Annotations: refresh, Description: "Refresh Hong Kong public holidays from the official 1823 feed. This replaces imported holidays and preserves parent exceptions."}, p.holidays)
	mcp.AddTool(server, &mcp.Tool{Name: "routine_school", Annotations: refresh, Description: "Refresh verified 2026 and 2027 Australian International School Hong Kong (AISHK) breaks from https://www.aishk.edu.hk/about-aishk/calendar. If calendars change or cannot be reached, saved dates stay in place. Public holidays are separate. General return is 25 Jan 2027. Use date exceptions for Reception and Prep orientation on 26 Jan and classes from 27 Jan."}, p.school)
}

func registerPlannerCore(server *mcp.Server, week mcp.ToolHandlerFor[struct{}, weekReply], template mcp.ToolHandlerFor[templateInput, planReply], schedule mcp.ToolHandlerFor[scheduleInput, planReply]) {
	external, local := true, false
	read := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &local}
	write := &mcp.ToolAnnotations{DestructiveHint: &external, OpenWorldHint: &local}
	mcp.AddTool(server, &mcp.Tool{Name: "routine_week", Annotations: read, Description: "Read the seven-day Hong Kong planner, saved templates, schedule rules and planner revision. Start and end times are minutes since local midnight. Read again after edits. Never retry a stale change without review."}, week)
	mcp.AddTool(server, &mcp.Tool{Name: "routine_template", Annotations: write, Description: "Save a named template with ordered steps or delete an unused template. Use 0 minutes for an untimed step shown for 5 minutes without a countdown. Saving an existing name updates every schedule using it."}, template)
	mcp.AddTool(server, &mcp.Tool{Name: "routine_schedule", Annotations: write, Description: "Save a weekly rule or a single date exception, or delete a rule by index. A date exception overrides just the overlapping interval. For a day off supply date and an explicit empty template."}, schedule)
}

type planStep struct {
	Name    string `json:"name" jsonschema:"Activity name up to 48 characters."`
	Minutes int    `json:"minutes" jsonschema:"Whole minutes. Use 0 for an untimed step displayed for 5 minutes."`
}
type templateInput struct {
	Expected int64      `json:"expected" jsonschema:"Planner revision from routine_week."`
	Action   string     `json:"action" jsonschema:"save or delete."`
	Name     string     `json:"name" jsonschema:"Exact template name up to 48 characters."`
	Steps    []planStep `json:"steps,omitempty" jsonschema:"For save only. Supply 1 to 12 steps in execution order."`
}
type scheduleInput struct {
	Expected   int64   `json:"expected" jsonschema:"Planner revision from routine_week."`
	Action     string  `json:"action" jsonschema:"save or delete."`
	Index      int     `json:"index" jsonschema:"Zero-based rule index from routine_week. Use -1 to append a new rule."`
	Template   *string `json:"template,omitempty" jsonschema:"Required for save. Existing template name or empty string for a full day off on one date."`
	Mask       int     `json:"mask,omitempty" jsonschema:"Weekly weekdays as a bit mask. Mon 1, Tue 2, Wed 4, Thu 8, Fri 16, Sat 32, Sun 64. Sum selected values. Omit for a date."`
	End        int     `json:"end_minute,omitempty" jsonschema:"Finish time in minutes after Hong Kong midnight, 1 to 1440 inclusive. Trailing untimed steps start at the finish time. Earlier untimed steps each occupy 5 minutes within the routine. Omit for a day off."`
	Date       string  `json:"date,omitempty" jsonschema:"Hong Kong date YYYY-MM-DD for a single exception instead of mask."`
	Skip       bool    `json:"skip_holidays,omitempty" jsonschema:"Weekly rules only. Skip imported Hong Kong public holidays."`
	SkipSchool bool    `json:"skip_school,omitempty" jsonschema:"Weekly rules only. Skip imported AISHK school breaks independently of public holidays. Off by default."`
}
type refreshInput struct {
	Expected int64 `json:"expected" jsonschema:"Planner revision from routine_week."`
}
type planReply struct {
	Status string `json:"status" jsonschema:"applied, unchanged, review, stale, active, invalid or unavailable. Only applied changes the plan."`
}

func (p plannerTools) template(ctx context.Context, _ *mcp.CallToolRequest, in templateInput) (*mcp.CallToolResult, planReply, error) {
	change := routine.PlanChange{Expected: in.Expected, Template: routine.Template{Name: in.Name}}
	switch in.Action {
	case "save":
		change.Action = "template"
		for _, s := range in.Steps {
			change.Template.Steps = append(change.Template.Steps, routine.Step{Name: s.Name, Minutes: s.Minutes})
		}
	case "delete":
		if len(in.Steps) > 0 {
			return nil, planReply{}, errors.New("omit steps when deleting a template")
		}
		change.Action = "delete-template"
	default:
		return nil, planReply{}, errors.New("template action must be save or delete")
	}
	return p.change(ctx, change)
}

func (p plannerTools) schedule(ctx context.Context, _ *mcp.CallToolRequest, in scheduleInput) (*mcp.CallToolResult, planReply, error) {
	change := routine.PlanChange{Expected: in.Expected, Index: in.Index}
	switch in.Action {
	case "save":
		if in.Template == nil {
			return nil, planReply{}, errors.New("provide a template name or an explicit empty string for a day off")
		}
		if in.Date != "" && in.SkipSchool {
			return nil, planReply{}, errors.New("skip_school applies only to weekly rules")
		}
		change.Action = "rule"
		change.Rule = routine.Rule{Template: *in.Template, Mask: in.Mask, End: in.End, Date: in.Date, SkipHolidays: in.Skip, SkipSchool: in.SkipSchool}
	case "delete":
		if in.Template != nil || in.Mask != 0 || in.End != 0 || in.Date != "" || in.Skip || in.SkipSchool {
			return nil, planReply{}, errors.New("delete by rule index only")
		}
		change.Action = "delete-rule"
	default:
		return nil, planReply{}, errors.New("schedule action must be save or delete")
	}
	return p.change(ctx, change)
}

func (p plannerTools) holidays(ctx context.Context, _ *mcp.CallToolRequest, in refreshInput) (*mcp.CallToolResult, planReply, error) {
	return p.change(ctx, routine.PlanChange{Expected: in.Expected, Action: "holidays"})
}

func (p plannerTools) school(ctx context.Context, _ *mcp.CallToolRequest, in refreshInput) (*mcp.CallToolResult, planReply, error) {
	return p.change(ctx, routine.PlanChange{Expected: in.Expected, Action: "school"})
}

func (p plannerTools) change(ctx context.Context, change routine.PlanChange) (*mcp.CallToolResult, planReply, error) {
	change.Actor = p.actor
	status, err := p.store.ChangePlan(ctx, change)
	if err != nil {
		return nil, planReply{}, errors.New("planner update unavailable")
	}
	return nil, planReply{Status: status}, nil
}

type weekReply struct {
	Revision     int64           `json:"revision"`
	Templates    []savedTemplate `json:"templates"`
	Rules        []savedRule     `json:"rules"`
	Days         []plannedDay    `json:"days"`
	HolidayCount int             `json:"holiday_count"`
	SchoolCount  int             `json:"school_count"`
}
type savedTemplate struct {
	Name  string     `json:"name"`
	Steps []planStep `json:"steps"`
}
type savedRule struct {
	Index      int    `json:"index"`
	Template   string `json:"template"`
	Mask       int    `json:"mask"`
	End        int    `json:"end_minute"`
	Date       string `json:"date"`
	Skip       bool   `json:"skip_holidays"`
	SkipSchool bool   `json:"skip_school"`
}
type plannedDay struct {
	Date        string        `json:"date"`
	Holiday     string        `json:"holiday"`
	SchoolBreak string        `json:"school_break"`
	Steps       []plannedSlot `json:"steps"`
}
type plannedSlot struct {
	Name    string `json:"name"`
	Start   int    `json:"start_minute"`
	End     int    `json:"end_minute"`
	Untimed bool   `json:"untimed,omitempty" jsonschema:"When true the end marks when the step disappears without a countdown."`
}

func (p plannerTools) week(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, weekReply, error) {
	week, err := p.store.Planner(ctx)
	if err != nil {
		return nil, weekReply{}, errors.New("planner unavailable")
	}
	return nil, describeWeek(week), nil
}

// The MCP wire format includes stable field names, explicit indices for this
// revision, and empty arrays even when the store has no entries.
func describeWeek(w routine.Week) weekReply {
	out := weekReply{Revision: w.Revision, HolidayCount: w.HolidayCount, SchoolCount: w.SchoolCount, Templates: []savedTemplate{}, Rules: []savedRule{}, Days: []plannedDay{}}
	for _, t := range w.Templates {
		template := savedTemplate{Name: t.Name, Steps: []planStep{}}
		for _, step := range t.Steps {
			template.Steps = append(template.Steps, planStep{step.Name, step.Minutes})
		}
		out.Templates = append(out.Templates, template)
	}
	for i, r := range w.Rules {
		out.Rules = append(out.Rules, savedRule{Index: i, Template: r.Template, Mask: r.Mask, End: r.End, Date: r.Date, Skip: r.SkipHolidays, SkipSchool: r.SkipSchool})
	}
	for _, d := range w.Days {
		day := plannedDay{Date: d.Date, Holiday: d.Holiday, SchoolBreak: d.SchoolBreak, Steps: []plannedSlot{}}
		for _, step := range d.Steps {
			day.Steps = append(day.Steps, plannedSlot{Name: step.Name, Start: step.Start, End: step.End, Untimed: step.Untimed})
		}
		out.Days = append(out.Days, day)
	}
	return out
}
