package routine

import (
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

const dayMinutes = 24 * 60

var hkt = time.FixedZone("HKT", 8*60*60)

func hongKongDay(now int64) time.Time {
	y, m, d := time.UnixMilli(now).In(hkt).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, hkt)
}

// Resolve weekly and dated entries together so a short date exception leaves
// both sides of the base interval intact. A blank full-day entry masks the day.
type timeline struct {
	entries []policy.RoutineInterval
	slots   []Slot
}

func (t *timeline) add(slot Slot, priority policy.RoutinePriority) {
	t.slots = append(t.slots, slot)
	t.entries = append(t.entries, policy.RoutineInterval{ID: int64(len(t.slots)), Start: int64(slot.Start), End: int64(slot.End), Priority: priority})
}

func (t timeline) resolve() ([]Slot, bool) {
	if len(t.entries) == 0 {
		return nil, true
	}
	segments, ok := policy.ResolveSchedule(t.entries, 0, dayMinutes)
	if !ok {
		return nil, false
	}
	var result []Slot
	for _, part := range segments {
		id := part.Source.ID
		if id == 0 || t.slots[id-1].Name == "" {
			continue
		}
		slot := t.slots[id-1]
		slot.Start, slot.End = int(part.Start), int(part.End)
		result = append(result, slot)
	}
	return result, true
}

func (p planner) day(date time.Time) (Day, bool) {
	return p.expand((int(date.Weekday())+6)%7, date.Format(time.DateOnly))
}

func (p planner) expand(weekday int, date string) (Day, bool) {
	d := Day{Date: date, Holiday: p.Holidays[date], SchoolBreak: p.SchoolBreaks[date]}
	var t timeline
	p.addImports(&t, date)
	for _, rule := range p.Rules {
		priority := policy.Weekday
		if rule.Date != "" {
			if rule.Date != date {
				continue
			}
			priority = policy.SpecificDate
		} else if !policy.SchoolRoutineDay(weekday, rule.Mask, d.Holiday != "", rule.SkipHolidays, d.SchoolBreak != "", rule.SkipSchool) {
			continue
		}
		if rule.Template == "" {
			t.add(Slot{End: dayMinutes}, priority)
			continue
		}
		template, ok := p.template(rule.Template)
		if !ok {
			return Day{}, false
		}
		starts, ends, ok := policy.PrepareDisplayRoutine(rule.End, template.lengths())
		if !ok {
			return Day{}, false
		}
		for i, step := range template.Steps {
			t.add(Slot{Name: step.Name, Start: starts[i], End: ends[i], Untimed: step.Minutes == 0}, priority)
		}
	}
	var ok bool
	d.Steps, ok = t.resolve()
	return d, ok
}

func (t Template) lengths() []int {
	lengths := make([]int, len(t.Steps))
	for i, s := range t.Steps {
		lengths[i] = s.Minutes
	}
	return lengths
}

func (p planner) week(now int64) (Week, error) {
	w := Week{Revision: p.Revision, Templates: p.Templates, Rules: p.Rules, HolidayCount: len(p.Holidays), SchoolCount: len(p.SchoolBreaks)}
	date := hongKongDay(now)
	for offset := range 7 {
		d, ok := p.day(date.AddDate(0, 0, offset))
		if !ok {
			return Week{}, errInvalidPlan
		}
		w.Days = append(w.Days, d)
	}
	return w, nil
}

// Look up civil minutes in the disjoint ranges produced by ResolveSchedule.
func (p planner) at(now int64) (*Activity, *Plan, error) {
	date := hongKongDay(now)
	d, ok := p.day(date)
	if !ok {
		return nil, nil, errInvalidPlan
	}
	var minutes [dayMinutes]*Slot
	for i, s := range d.Steps {
		for m := s.Start; m < s.End; m++ {
			minutes[m] = &d.Steps[i]
		}
	}
	index := time.UnixMilli(now).Sub(date) / time.Minute
	active := minutes[index]
	if active == nil {
		return nil, nil, nil
	}
	instant := func(m int) int64 { return date.Add(time.Duration(m) * time.Minute).UnixMilli() }
	plan := Plan{Name: active.Name, Deadline: instant(active.End), Untimed: active.Untimed}
	current := begin(plan, "Weekly planner", instant(active.Start))
	var next *Plan
	if active.End < len(minutes) {
		if n := minutes[active.End]; n != nil {
			next = &Plan{Name: n.Name, Deadline: instant(n.End), Untimed: n.Untimed}
		}
	}
	return current, next, nil
}
