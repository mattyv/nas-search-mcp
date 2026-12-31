package routineweb

import (
	"context"
	_ "embed"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

type plannerService interface {
	Planner(context.Context) (routine.Week, error)
	ChangePlan(context.Context, routine.PlanChange) (string, error)
}

const plannerPath = "/planner"

func (s *server) showPlanner(w http.ResponseWriter, r *http.Request, status int, notice string) {
	s.showPlannerForm(w, r, status, notice, nil)
}

func (s *server) showPlannerForm(w http.ResponseWriter, r *http.Request, status int, notice string, failed *templateForm) {
	week, err := s.plans.Planner(r.Context())
	if err != nil {
		unavailable(w)
		return
	}
	if failed != nil {
		for _, saved := range week.Templates {
			if saved.Name == failed.Name {
				failed.Existing = true
				break
			}
		}
	}
	data := plannerPage{Week: week, HasCalendar: s.calendar != nil, Preview: s.origin == PreviewOrigin, Notice: notice, FailedTemplate: failed}
	renderPage(w, status, plannerScreen, data)
}

func (s *server) editPlanner(w http.ResponseWriter, r *http.Request, actor string) {
	change, ok := planChange(r.PostForm, actor)
	if !ok {
		notice, failed := templateValidation(r.PostForm)
		s.showPlannerForm(w, r, http.StatusBadRequest, notice, failed)
		return
	}
	status, err := s.plans.ChangePlan(r.Context(), change)
	if err != nil {
		unavailable(w)
		return
	}
	switch status {
	case "applied":
		http.Redirect(w, r, plannerPath, http.StatusSeeOther)
	case "stale":
		s.showPlanner(w, r, 409, "The plan changed. Review the latest version below before editing again.")
	case "active":
		s.showPlanner(w, r, 409, "That change would interrupt the current step. Try again when it ends.")
	case "invalid":
		s.showPlanner(w, r, 400, "No changes saved. Check that steps fit before the finish time, schedules at the same level do not overlap and any template you remove is unused.")
	case "unavailable":
		message := "Could not refresh holidays from 1823. Saved dates are unchanged."
		if change.Action == "school" {
			message = "Could not verify the AISHK calendar. Saved dates are unchanged. Check the school calendar before trying again."
		}
		s.showPlanner(w, r, 503, message)
	default:
		unavailable(w)
	}
}

// Form fields describe the edit. The store validates and resolves the schedule.
func planChange(f url.Values, actor string) (routine.PlanChange, bool) {
	for k, v := range f {
		if k != "step" && k != "minutes" && k != "day" && len(v) != 1 {
			return routine.PlanChange{}, false
		}
	}
	revision, err := strconv.ParseInt(f.Get("revision"), 10, 64)
	c := routine.PlanChange{Expected: revision, Actor: actor, Action: f.Get("action")}
	if err != nil {
		return c, false
	}
	name := strings.TrimSpace(f.Get("template"))
	switch c.Action {
	case "holidays", "school":
		return c, true
	case "template", "delete-template":
		c.Template.Name = name
		if c.Action == "delete-template" {
			return c, name != ""
		}
		var ok bool
		c.Template.Steps, ok = readSteps(f["step"], f["minutes"])
		return c, ok && name != ""
	case "rule", "delete-rule":
		index, err := strconv.Atoi(f.Get("index"))
		if err != nil || index < -1 {
			return c, false
		}
		c.Index = index
		if c.Action == "delete-rule" {
			return c, index >= 0
		}
		var ok bool
		c.Rule, ok = readRule(f, name)
		return c, ok
	}
	return c, false
}

const (
	maxRows         = 12
	schoolDays      = 0b0011111
	schoolDeparture = 7*60 + 45
)

func readSteps(names, minutes []string) ([]routine.Step, bool) {
	if len(names) != len(minutes) || len(names) > maxRows {
		return nil, false
	}
	var steps []routine.Step
	for i, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" && minutes[i] == "" {
			continue
		}
		n, err := strconv.Atoi(minutes[i])
		if name == "" || err != nil {
			return nil, false
		}
		steps = append(steps, routine.Step{Name: name, Minutes: n})
	}
	return steps, len(steps) > 0
}

func readRule(f url.Values, name string) (routine.Rule, bool) {
	rule := routine.Rule{Template: name, Date: f.Get("date")}
	if f.Has("date") {
		if _, err := time.Parse(time.DateOnly, rule.Date); err != nil || f.Has("day") || f.Has("skip") || f.Has("school") || !f.Has("template") {
			return rule, false
		}
		if name == "" {
			return rule, true
		}
	} else {
		if f.Has("school") && f.Get("school") != "on" {
			return rule, false
		}
		rule.SkipSchool = f.Has("school")
		rule.SkipHolidays = f.Has("skip")
		for _, d := range f["day"] {
			day, err := strconv.Atoi(d)
			if err != nil || !weekday(day) || rule.Mask&day != 0 {
				return rule, false
			}
			rule.Mask |= day
		}
		if rule.Mask == 0 || name == "" {
			return rule, false
		}
	}
	end, err := time.Parse("15:04", f.Get("time"))
	if err != nil {
		return rule, false
	}
	rule.End = end.Hour()*60 + end.Minute()
	if rule.End == 0 {
		rule.End = 24 * 60
	}
	return rule, true
}

type dayChoice struct {
	Bit   int
	Label string
}

var weekdays = []dayChoice{{1, "Mon"}, {2, "Tue"}, {4, "Wed"}, {8, "Thu"}, {16, "Fri"}, {32, "Sat"}, {64, "Sun"}}

func weekday(day int) bool {
	for _, d := range weekdays {
		if day == d.Bit {
			return true
		}
	}
	return false
}

type plannerPage struct {
	HasCalendar bool
	routine.Week
	Preview        bool
	Notice         string
	FailedTemplate *templateForm
}

type ruleForm struct {
	Revision  int64
	Templates []routine.Template
	Index     int
	Dated     bool
	routine.Rule
}

func (p plannerPage) RuleForm(index int, r routine.Rule) ruleForm {
	return ruleForm{Revision: p.Revision, Templates: p.Templates, Index: index, Rule: r, Dated: r.Date != ""}
}

func (p plannerPage) Weekly() ruleForm {
	return p.RuleForm(-1, routine.Rule{Mask: schoolDays, End: schoolDeparture})
}

func (p plannerPage) Exception() ruleForm {
	form := p.RuleForm(-1, routine.Rule{End: schoolDeparture})
	form.Dated = true
	if len(p.Days) > 0 {
		form.Date = p.Days[0].Date
	}
	return form
}

type templateForm struct {
	Revision int64
	Existing bool
	Name     string
	Rows     []templateRow
}

func (f templateForm) ExtraOpen() bool {
	for _, row := range f.Rows[3:] {
		if row.Name != "" || row.Minutes != "" {
			return true
		}
	}
	return false
}

func (p plannerPage) Editor(t routine.Template) templateForm {
	if p.FailedTemplate != nil && p.FailedTemplate.Existing && p.FailedTemplate.Name == t.Name {
		return *p.FailedTemplate
	}
	form := templateForm{Revision: p.Revision, Existing: true, Name: t.Name, Rows: make([]templateRow, maxRows)}
	for i, step := range t.Steps {
		if i >= maxRows {
			break
		}
		form.Rows[i] = templateRow{Name: step.Name, Minutes: strconv.Itoa(step.Minutes)}
	}
	return form
}

func (p plannerPage) Example() templateForm {
	if p.FailedTemplate != nil && !p.FailedTemplate.Existing {
		return *p.FailedTemplate
	}
	form := p.Editor(routine.Template{Name: "School morning", Steps: []routine.Step{
		{Name: "Get dressed", Minutes: 15}, {Name: "Breakfast", Minutes: 20}, {Name: "Brush teeth", Minutes: 2},
	}})
	form.Existing = false
	// A new form should never default to overwriting a saved template.
	if len(p.Templates) > 0 {
		form.Name = ""
	}
	return form
}

type templateRow struct{ Name, Minutes string }

// Keep raw form values so a validation error never discards a parent's entries.
func templateValidation(f url.Values) (string, *templateForm) {
	const fallback = "Check the template, dates and times. No changes saved."
	if f.Get("action") != "template" {
		return fallback, nil
	}
	names, minutes := f["step"], f["minutes"]
	if len(names) != len(minutes) || len(names) > maxRows {
		return fallback, nil
	}
	form := &templateForm{Name: f.Get("template"), Rows: make([]templateRow, maxRows)}
	form.Revision, _ = strconv.ParseInt(f.Get("revision"), 10, 64)
	for i := range names {
		form.Rows[i] = templateRow{Name: names[i], Minutes: minutes[i]}
	}
	for i := range names {
		if (strings.TrimSpace(names[i]) == "") != (minutes[i] == "") {
			return "Step " + strconv.Itoa(i+1) + " needs both an activity and minutes, or neither.", form
		}
	}
	return fallback, form
}

func planDate(date string) time.Time { d, _ := time.Parse(time.DateOnly, date); return d }

func minuteTime(n int) time.Time { return time.Time{}.Add(time.Duration(n) * time.Minute) }

func weekdayList(mask int) string {
	var labels []string
	for _, d := range weekdays {
		if mask&d.Bit != 0 {
			labels = append(labels, d.Label)
		}
	}
	return strings.Join(labels, " · ")
}

//go:embed planner.html
var plannerMarkup string
var plannerScreen = template.Must(template.New("planner").Funcs(template.FuncMap{
	"weekdays":  func() []dayChoice { return weekdays },
	"checked":   func(mask, bit int) bool { return mask&bit != 0 },
	"dayList":   weekdayList,
	"minute":    func(n int) string { return minuteTime(n).Format("3:04 PM") },
	"inputTime": func(n int) string { return minuteTime(n).Format("15:04") },
	"badge":     func(d string) string { return planDate(d).Format("Mon") },
	"brief":     func(d string) string { return planDate(d).Format("2 Jan") },
	"full":      func(d string) string { return planDate(d).Format("Mon, 2 Jan 2006") },
	"last":      func(steps []routine.Slot) int { return len(steps) - 1 },
}).Parse(plannerMarkup))
