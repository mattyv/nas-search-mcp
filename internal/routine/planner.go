package routine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// The planner and live timer have separate revisions. Editing a future week
// must not invalidate a confirmation about a running manual timer.
const plannerSchema = `CREATE TABLE IF NOT EXISTS routine_plans (
 revision INTEGER PRIMARY KEY CHECK(revision>0),
 recorded_ms INTEGER NOT NULL, actor TEXT NOT NULL, action TEXT NOT NULL,
 document BLOB NOT NULL)`

type planner struct {
	Imports      []CalendarEvent
	Revision     int64
	Templates    []Template
	Rules        []Rule
	Holidays     map[string]string
	SchoolBreaks map[string]string
}

var errInvalidPlan = errors.New("invalid routine plan")

func (s *Store) Planner(ctx context.Context) (Week, error) {
	p, err := readPlanner(ctx, s.db)
	if err != nil {
		return Week{}, err
	}
	return p.week(s.now().UnixMilli())
}

func (s *Store) ChangePlan(ctx context.Context, c PlanChange) (string, error) {
	if !field(c.Actor, 320) {
		return "invalid", nil
	}
	// Never hold the household's only writer while waiting for a remote calendar.
	if c.Action == "calendar" {
		event, status := s.selection(ctx, c.Event)
		if status != "" {
			return status, nil
		}
		c.Event = event
	}
	var updates map[string]CalendarEvent
	if c.Action == "refresh-calendar" {
		events, status, err := s.refreshInput(ctx, c.Expected)
		if err != nil || status != "" {
			return status, err
		}
		updates = events
	}
	var holidays map[string]string
	var fetch func(context.Context) (map[string]string, error)
	switch c.Action {
	case "holidays":
		fetch = s.fetchHolidays
	case "school":
		fetch = s.fetchSchool
	}
	if fetch != nil {
		fetched, err := fetch(ctx)
		if err != nil || len(fetched) == 0 {
			return "unavailable", nil
		}
		holidays = fetched
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	p, err := readPlanner(ctx, tx)
	if err != nil {
		return "", err
	}
	if !policy.PlanRevision(c.Expected, p.Revision) {
		return "stale", nil
	}
	now := s.now().UnixMilli()
	if c.Action == "calendar" && !policy.CalendarCandidate(c.Event.Start, c.Event.End, now, hongKongDay(now).AddDate(0, 0, 7).UnixMilli(), c.Event.AllDay) {
		return "stale", nil
	}
	h, err := load(ctx, tx, now)
	if err != nil {
		return "", err
	}
	if err = h.catchUp(ctx, tx); err != nil {
		return "", err
	}
	if err = h.applySchedule(ctx, tx, p, false); err != nil {
		return "", err
	}
	if c.Action == "refresh-calendar" {
		if status := p.reconcile(updates, now); status != "applied" {
			return status, nil
		}
	} else if !p.edit(c, holidays) {
		return "invalid", nil
	}
	if !p.valid() {
		return "invalid", nil
	}
	if err = h.applySchedule(ctx, tx, p, true); errors.Is(err, errActive) {
		return "active", nil
	} else if err != nil {
		return "", err
	}
	p.Revision++
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO routine_plans(revision,recorded_ms,actor,action,document) VALUES(?,?,?,?,?)`, p.Revision, now, c.Actor, c.Action, data)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return "applied", nil
}

type planReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readPlanner(ctx context.Context, db planReader) (planner, error) {
	var p planner
	var data []byte
	err := db.QueryRowContext(ctx, "SELECT document FROM routine_plans ORDER BY revision DESC LIMIT 1").Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(data, &p)
	return p, err
}

func (p planner) templateIndex(name string) int {
	return slices.IndexFunc(p.Templates, func(t Template) bool { return t.Name == name })
}
func (p planner) template(name string) (Template, bool) {
	i := p.templateIndex(name)
	if i < 0 {
		return Template{}, false
	}
	return p.Templates[i], true
}
func (p *planner) edit(c PlanChange, holidays map[string]string) bool {
	switch c.Action {
	case "calendar", "delete-calendar", "freeze-calendar":
		return p.editImport(c)
	case "template":
		i := p.templateIndex(c.Template.Name)
		if i < 0 {
			p.Templates = append(p.Templates, c.Template)
		} else {
			p.Templates[i] = c.Template
		}
	case "delete-template":
		i := p.templateIndex(c.Template.Name)
		if i < 0 {
			return false
		}
		p.Templates = slices.Delete(p.Templates, i, i+1)
	case "rule":
		if c.Index == -1 {
			p.Rules = append(p.Rules, c.Rule)
		} else if c.Index >= 0 && c.Index < len(p.Rules) {
			p.Rules[c.Index] = c.Rule
		} else {
			return false
		}
	case "delete-rule":
		if c.Index < 0 || c.Index >= len(p.Rules) {
			return false
		}
		p.Rules = slices.Delete(p.Rules, c.Index, c.Index+1)
	case "holidays":
		p.Holidays = holidays
	case "school":
		p.SchoolBreaks = holidays
	default:
		return false
	}
	return true
}

func planName(name string) bool { return field(name, 192) && utf8.RuneCountInString(name) <= 48 }
func (p planner) valid() bool {
	if len(p.Templates) > 32 || len(p.Rules) > 128 || !p.validImports() {
		return false
	}
	for _, t := range p.Templates {
		if !planName(t.Name) {
			return false
		}
		for _, s := range t.Steps {
			if !planName(s.Name) {
				return false
			}
		}
		if !policy.ValidDisplayTemplate(t.lengths()) {
			return false
		}
	}
	dates := map[string]time.Time{}
	for _, r := range p.Rules {
		if r.Date == "" {
			if r.Mask < 1 || r.Mask > 127 || r.Template == "" {
				return false
			}
		} else {
			date, err := time.ParseInLocation(time.DateOnly, r.Date, hkt)
			if err != nil || r.Mask != 0 || r.SkipHolidays || r.SkipSchool || r.Template == "" && r.End != 0 {
				return false
			}
			dates[r.Date] = date
		}
	}
	// Check every recurring combination even if this week's holidays hide it.
	for weekday := range 7 {
		if _, ok := p.expand(weekday, ""); !ok {
			return false
		}
	}
	for _, date := range dates {
		if _, ok := p.day(date); !ok {
			return false
		}
	}
	return true
}

var errActive = errors.New("scheduled step already active")

func (h *snapshot) applySchedule(ctx context.Context, tx *sql.Tx, p planner, editing bool) error {
	current, next, err := p.at(h.Now)
	if err != nil {
		return err
	}
	same := reflect.DeepEqual(current, h.Current)
	switch policy.PlanActivation(h.Current != nil, h.Scheduled, same) {
	case "manual":
		return nil
	case "active":
		if editing {
			return errActive
		}
	}
	if same && reflect.DeepEqual(next, h.Following) {
		return nil
	}
	h.Current, h.Following, h.Scheduled = current, next, current != nil
	return h.append(ctx, tx, nil)
}

// Future planned steps are display hints. Only explicitly queued commands
// belong in the journal queue and reserve time across a manual override.
func (h *snapshot) view() State {
	result := h.State
	if len(result.Queue) == 0 && h.Following != nil {
		result.Queue = []Plan{*h.Following}
	}
	return result
}
