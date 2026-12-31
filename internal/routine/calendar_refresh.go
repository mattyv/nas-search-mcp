package routine

import (
	"context"
	"slices"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// Read outside the write transaction. ChangePlan checks the revision again
// under the writer lock so a parent can always edit during a slow fetch.
func (s *Store) refreshInput(ctx context.Context, expected int64) (map[string]CalendarEvent, string, error) {
	p, err := readPlanner(ctx, s.db)
	if err != nil {
		return nil, "", err
	}
	if !policy.PlanRevision(expected, p.Revision) {
		return nil, "stale", nil
	}
	now := s.now().UnixMilli()
	if !p.tracking(now) {
		return nil, "unchanged", nil
	}
	if !s.calendarEnabled() {
		return nil, "unavailable", nil
	}
	start := hongKongDay(now)
	entries, err := s.calendarSource(ctx, start, start.AddDate(0, 0, 7))
	if err != nil {
		return nil, "unavailable", nil
	}
	updates := make(map[string]CalendarEvent, len(entries))
	for _, event := range entries {
		if _, exists := updates[event.Key]; exists || event.Key == "" {
			return nil, "unavailable", nil
		}
		updates[event.Key] = event
	}
	return updates, "", nil
}

func (p planner) tracking(now int64) bool {
	return slices.ContainsFunc(p.Imports, func(e CalendarEvent) bool {
		return policy.CalendarTracked(e.Follow, e.End, now)
	})
}

// Only the times may change. Keep parent labels and never journal source titles.
func (p *planner) reconcile(updates map[string]CalendarEvent, now int64) string {
	until := hongKongDay(now).AddDate(0, 0, 7).UnixMilli()
	next := make([]CalendarEvent, 0, len(p.Imports))
	changed := false
	for _, old := range p.Imports {
		e, found := updates[old.Key]
		live := policy.CalendarTracked(old.Follow, old.End, now)
		eligible := found && !e.Cancelled && policy.CalendarCandidate(e.Start, e.End, now, until, e.AllDay)
		sameTimes := old.Start == e.Start && old.End == e.End
		switch policy.CalendarUpdate(old.Follow, live, found, e.Cancelled, old.AllDay == e.AllDay, sameTimes, eligible) {
		case "keep":
		case "remove":
			changed = true
			continue
		case "move":
			old.Start, old.End = e.Start, e.End
			changed = true
		default:
			return "review"
		}
		next = append(next, old)
	}
	if !changed {
		return "unchanged"
	}
	p.Imports = next
	return "applied"
}

func (s *Store) WatchCalendar(ctx context.Context, ticks <-chan time.Time) {
	if s.demoCalendar || s.calendarSource == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ticks:
			if !ok {
				return
			}
			if s.calendarEnabled() {
				s.checkCalendar(ctx)
			}
		}
	}
}

func (s *Store) checkCalendar(ctx context.Context) {
	p, err := readPlanner(ctx, s.db)
	status := "unavailable"
	if err == nil {
		if !p.tracking(s.now().UnixMilli()) {
			return
		}
		status, err = s.ChangePlan(ctx, PlanChange{Actor: "Calendar sync", Action: "refresh-calendar", Expected: p.Revision})
		if err != nil {
			status = "unavailable"
		}
	}
	check := s.now().In(hkt).Format("2 Jan 2006 15:04 HKT") + " · " + status
	s.lastCalendarCheck.Store(&check)
}
