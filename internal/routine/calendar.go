package routine

import (
	"context"
	"slices"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

type CalendarSource func(context.Context, time.Time, time.Time) ([]CalendarEvent, error)

// Configure once before the first request. The disposable service always injects
// its fictional source, even when credentials exist in the process environment.
func (s *Store) SetCalendar(source CalendarSource, demo bool) {
	s.calendarSource = source
	s.calendarConnected = nil
	s.demoCalendar = demo
}

// The source remains stable while parents connect or disconnect credentials.
func (s *Store) SetManagedCalendar(source CalendarSource, connected func() bool) {
	s.SetCalendar(source, false)
	s.calendarConnected = connected
}

func (s *Store) calendarEnabled() bool {
	return s.calendarSource != nil && (s.calendarConnected == nil || s.calendarConnected())
}

func (s *Store) Calendar(ctx context.Context) (Calendar, error) {
	p, err := readPlanner(ctx, s.db)
	if err != nil {
		return Calendar{}, err
	}
	page := Calendar{Revision: p.Revision, Demo: s.demoCalendar, Enabled: s.calendarEnabled(), Saved: p.Imports}
	if check := s.lastCalendarCheck.Load(); check != nil {
		page.LastCheck = *check
	}
	if page.Enabled {
		page.Events, err = s.candidates(ctx)
	}
	return page, err
}

func (s *Store) candidates(ctx context.Context) ([]CalendarEvent, error) {
	now := s.now().UnixMilli()
	start := hongKongDay(now)
	until := start.AddDate(0, 0, 7)
	entries, err := s.calendarSource(ctx, start, until)
	if err != nil {
		return nil, err
	}
	var selected []CalendarEvent
	for _, event := range entries {
		if !event.Cancelled && policy.CalendarCandidate(event.Start, event.End, now, until.UnixMilli(), event.AllDay) {
			selected = append(selected, event)
		}
	}
	return selected, nil
}

// Re-read the event outside the writer lock. Never trust a submitted event
// title, calendar type or interval. The journal only needs the display label.
func (s *Store) selection(ctx context.Context, input CalendarEvent) (CalendarEvent, string) {
	if !s.calendarEnabled() {
		return CalendarEvent{}, "unavailable"
	}
	entries, err := s.candidates(ctx)
	if err != nil {
		return CalendarEvent{}, "unavailable"
	}
	for _, event := range entries {
		if event.Key != input.Key || event.Start != input.Start || event.End != input.End {
			continue
		}
		if event.AllDay && input.Label != "" || !event.AllDay && !planName(input.Label) {
			return CalendarEvent{}, "invalid"
		}
		event.Title = ""
		event.Label = input.Label
		event.Follow = input.Follow
		return event, ""
	}
	return CalendarEvent{}, "stale"
}

func (p *planner) editImport(c PlanChange) bool {
	i := slices.IndexFunc(p.Imports, func(event CalendarEvent) bool { return event.Key == c.Event.Key })
	switch {
	case c.Action == "delete-calendar":
		if i < 0 {
			return false
		}
		p.Imports = slices.Delete(p.Imports, i, i+1)
	case c.Action == "freeze-calendar":
		if i < 0 || !p.Imports[i].Follow {
			return false
		}
		p.Imports[i].Follow = false
	case i >= 0:
		p.Imports[i] = c.Event
	default:
		p.Imports = append(p.Imports, c.Event)
	}
	return true
}

// Imported times sit below explicit date rules. A selected timed activity can
// still run on a selected day off. The existing resolver checks both tiers.
func (p planner) validImports() bool {
	if len(p.Imports) == 0 {
		return true
	}
	if len(p.Imports) > 128 {
		return false
	}
	entries := make([]policy.RoutineInterval, len(p.Imports))
	for i, e := range p.Imports {
		entries[i] = policy.RoutineInterval{ID: int64(i + 1), Start: e.Start, End: e.End, Priority: policy.CalendarPriority(e.AllDay)}
	}
	_, ok := policy.ResolveSchedule(entries, 0, 253402300799999)
	return ok
}

func (p planner) addImports(t *timeline, date string) {
	if date == "" || len(p.Imports) == 0 {
		return
	}
	day, err := time.ParseInLocation(time.DateOnly, date, hkt)
	if err != nil {
		return
	}
	for _, e := range p.Imports {
		from, to := policy.CalendarSlice(e.Start, e.End, day.UnixMilli())
		if from != to {
			t.add(Slot{Name: e.Label, Start: from, End: to}, policy.CalendarPriority(e.AllDay))
		}
	}
}
