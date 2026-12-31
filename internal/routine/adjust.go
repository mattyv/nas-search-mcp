package routine

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

func (h *snapshot) adjust(ctx context.Context, tx *sql.Tx, c Command) (Result, error) {
	r := Result{State: h.view(), Status: "invalid"}
	if !field(c.ID, 128) || !field(c.Device, 128) || !field(c.Actor, 320) {
		return r, nil
	}
	prior, revision, err := lookup(ctx, tx, c)
	if err != nil {
		return Result{}, err
	}
	r.Status = policy.RoutineAdjustWrite(c.Expected, h.Revision, h.Current != nil, h.Scheduled, c.Choice, revision != 0, prior == c)
	if r.Status == "replay" {
		r.AppliedRevision = revision
		return r, nil
	}
	if r.Status != "applied" {
		return r, nil
	}
	staged := *h
	staged.Queue = append([]Plan(nil), h.Queue...)
	staged.Actors = append([]string(nil), h.Actors...)
	if c.Choice == "cancel" {
		if c.Plan != (Plan{}) {
			r.Status = "invalid"
			return r, nil
		}
		staged.Current = nil
		staged.Following = nil
		if len(staged.Queue) > 0 {
			staged.Current = begin(staged.Queue[0], staged.Actors[0], staged.Now)
			staged.Queue, staged.Actors = staged.Queue[1:], staged.Actors[1:]
		} else {
			p, e := readPlanner(ctx, tx)
			if e != nil {
				return Result{}, e
			}
			staged.Current, staged.Following, e = p.at(staged.Now)
			if e != nil {
				return Result{}, e
			}
			staged.Scheduled = staged.Current != nil
		}
	} else {
		if !policy.RoutineAdjustPlan(c.Plan.Name == "", c.Plan.Deadline, h.Current.Plan.Deadline) {
			r.Status = "invalid"
			return r, nil
		}
		cutoff := policy.RoutineEnd(h.Current.Started, 86400000, 0)
		if cutoff == 0 {
			cutoff = math.MaxInt64
		}
		decision := policy.ApplyTimer(policy.TimerState{Activity: 1, Started: h.Current.Started, Ends: h.Current.Ends}, policy.TimerCommand{Now: h.Now, ID: 1, Kind: "extend", Amount: c.Plan.Duration, Cutoff: cutoff})
		if decision.Status != "applied" {
			r.Status = "invalid"
			return r, nil
		}
		current := *h.Current
		current.Ends = decision.State.Ends
		current.Plan.Duration = current.Ends - current.Started
		staged.Current = &current
		p, e := readPlanner(ctx, tx)
		if e != nil {
			return Result{}, e
		}
		overlap, e := staged.overlapsSchedule(p, false)
		if e != nil {
			return Result{}, e
		}
		if overlap {
			r.Status = "overlap"
			return r, nil
		}
		if !staged.queueValid() {
			r.Status = "invalid"
			return r, nil
		}
	}
	*h = staged
	if err = h.append(ctx, tx, &c); err != nil {
		return Result{}, err
	}
	r.State, r.AppliedRevision = h.view(), h.Revision
	return r, nil
}

func (h *snapshot) queueEnd() int64 {
	if h.Current == nil {
		return 0
	}
	end := h.Current.Ends
	for _, p := range h.Queue {
		end = policy.RoutineEnd(end, p.Duration, p.Deadline)
		if end == 0 {
			return 0
		}
	}
	return end
}
func (h *snapshot) queueValid() bool { return h.queueEnd() != 0 }

func (h *snapshot) overlapsSchedule(p planner, ignoreCurrent bool) (bool, error) {
	end := h.queueEnd()
	if end == 0 {
		return false, nil
	}
	if !policy.RoutineScanBound(h.Now, end) {
		return true, nil
	}
	for day := hongKongDay(h.Now); day.UnixMilli() < end; day = day.AddDate(0, 0, 1) {
		d, ok := p.day(day)
		if !ok {
			return false, errInvalidPlan
		}
		for _, slot := range d.Steps {
			start := day.Add(time.Duration(slot.Start) * time.Minute).UnixMilli()
			finish := day.Add(time.Duration(slot.End) * time.Minute).UnixMilli()
			if policy.RoutineScheduleBlocks(h.Now, end, start, finish, ignoreCurrent) {
				return true, nil
			}
		}
	}
	return false, nil
}
