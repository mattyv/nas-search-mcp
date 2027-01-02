package routine

import (
	"context"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

type OfflineWeek struct {
	State        State
	PlanRevision int64
	Until        int64
	Slots        []OfflineSlot
}

type OfflineSlot struct {
	Name       string
	Start, End int64
	Untimed    bool `json:",omitempty"`
}

// Read both revisions under the same writer lock as a normal display poll.
// Resolve the immutable plan after releasing it so a forecast never holds up an edit.
func (s *Store) Offline(ctx context.Context) (OfflineWeek, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return OfflineWeek{}, err
	}
	defer tx.Rollback()
	p, err := readPlanner(ctx, tx)
	if err != nil {
		return OfflineWeek{}, err
	}
	h, err := load(ctx, tx, s.now().UnixMilli())
	if err != nil {
		return OfflineWeek{}, err
	}
	if err = h.catchUp(ctx, tx); err != nil {
		return OfflineWeek{}, err
	}
	if h.Current == nil {
		if err = h.applySchedule(ctx, tx, p, false); err != nil {
			return OfflineWeek{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return OfflineWeek{}, err
	}
	return h.forecast(p)
}

func (h *snapshot) forecast(p planner) (OfflineWeek, error) {
	day := hongKongDay(h.Now)
	until := day.AddDate(0, 0, 7).UnixMilli()
	w := OfflineWeek{State: h.view(), PlanRevision: p.Revision, Until: until}
	cursor := h.Now
	if h.Current != nil {
		current := h.Current
		cursor = w.appendActivity(current)
		for i, plan := range h.Queue {
			if cursor >= until {
				break
			}
			cursor = w.appendActivity(begin(plan, h.Actors[i], cursor))
		}
	}
	for cursor < until {
		date := hongKongDay(cursor)
		end := date.AddDate(0, 0, 1).UnixMilli()
		if err := w.appendScheduled(p, date, cursor, end); err != nil {
			return OfflineWeek{}, err
		}
		cursor = end
	}
	return w, nil
}

func (w *OfflineWeek) appendActivity(a *Activity) int64 {
	end := min(a.Ends, w.Until)
	w.Slots = append(w.Slots, OfflineSlot{Name: a.Plan.Name, Start: a.Started, End: end, Untimed: a.Plan.Untimed})
	return end
}

// Resolve at millisecond precision from the end of the explicit queue.
// A manual deadline can land in the middle of a scheduled minute.
func (w *OfflineWeek) appendScheduled(p planner, date time.Time, start, end int64) error {
	d, ok := p.day(date)
	if !ok {
		return errInvalidPlan
	}
	if len(d.Steps) == 0 {
		return nil
	}
	entries := make([]policy.RoutineInterval, len(d.Steps))
	instant := func(m int) int64 { return date.Add(time.Duration(m) * time.Minute).UnixMilli() }
	for i, slot := range d.Steps {
		entries[i] = policy.RoutineInterval{ID: int64(i + 1), Start: instant(slot.Start), End: instant(slot.End), Priority: policy.Weekday}
	}
	segments, ok := policy.ResolveSchedule(entries, start, end)
	if !ok {
		return errInvalidPlan
	}
	for _, s := range segments {
		if s.Source.ID != 0 {
			step := d.Steps[s.Source.ID-1]
			w.Slots = append(w.Slots, OfflineSlot{Name: step.Name, Start: s.Start, End: s.End, Untimed: step.Untimed})
		}
	}
	return nil
}
