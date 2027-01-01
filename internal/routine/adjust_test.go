package routine

import (
	"context"
	"testing"
)

func TestAdjustCurrentTimer(t *testing.T) {
	f := setup(t)
	f.apply(command("start", 0, "start"), "applied")
	f.apply(command("next", 1, "queue"), "applied")
	c := Command{ID: "extend", Actor: "A", Device: "clock-mcp", Choice: "extend", Expected: 2, Plan: Plan{Duration: 30000}}
	got, err := f.s.Adjust(context.Background(), c)
	if err != nil || got.Status != "applied" || got.State.Current.Ends != f.now+90000 {
		t.Fatalf("extend: %+v %v", got, err)
	}
	got, err = f.s.Adjust(context.Background(), c)
	if err != nil || got.Status != "replay" || got.AppliedRevision != 3 {
		t.Fatalf("replay: %+v %v", got, err)
	}
	cancel := Command{ID: "cancel", Actor: "A", Device: "clock-mcp", Choice: "cancel", Expected: 3}
	got, err = f.s.Adjust(context.Background(), cancel)
	if err != nil || got.Status != "applied" || got.State.Current == nil || got.State.Current.Started != f.now || len(got.State.Queue) != 0 {
		t.Fatalf("cancel: %+v %v", got, err)
	}
}

func TestAdjustProtectsDeadlinesAndScheduledSteps(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 60 * 60000
	state := f.snapshot()
	start := command("manual", state.Revision, "start")
	start.Plan.Duration = 5 * 60000
	f.apply(start, "applied")
	queued := command("departure", state.Revision+1, "queue")
	queued.Plan = Plan{Name: "Departure", Deadline: f.now + 8*60000}
	f.apply(queued, "applied")
	c := Command{ID: "too-long", Actor: "A", Device: "clock-mcp", Choice: "extend", Expected: state.Revision + 2, Plan: Plan{Duration: 4 * 60000}}
	result, err := f.s.Adjust(context.Background(), c)
	if err != nil || result.Status != "invalid" || f.snapshot().Revision != c.Expected {
		t.Fatalf("deadline: %+v %v", result, err)
	}
	c.Expected--
	result, err = f.s.Adjust(context.Background(), c)
	if err != nil || result.Status != "stale" {
		t.Fatalf("stale: %+v %v", result, err)
	}
	f.now += 10 * 60000
	state = f.snapshot()
	c = Command{ID: "scheduled", Actor: "A", Device: "clock-mcp", Choice: "cancel", Expected: state.Revision}
	result, err = f.s.Adjust(context.Background(), c)
	if err != nil || result.Status != "invalid" {
		t.Fatalf("scheduled: %+v %v", result, err)
	}
}

func TestMCPFutureScheduleOverlap(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 60 * 60000
	state := f.snapshot()
	c := command("overlap", state.Revision, "start")
	c.Device = "clock-mcp"
	c.Plan.Duration = 11 * 60000
	f.apply(c, "overlap")
	c.Plan.Duration = 5 * 60000
	f.apply(c, "applied")
	extend := Command{ID: "extension", Actor: "A", Device: "clock-mcp", Choice: "extend", Expected: state.Revision + 1, Plan: Plan{Duration: 6 * 60000}}
	result, err := f.s.Adjust(context.Background(), extend)
	if err != nil || result.Status != "overlap" || result.State.Current.Ends != f.now+5*60000 {
		t.Fatalf("extension overlap: %+v %v", result, err)
	}
}

func TestCancelResumesScheduledAndApplyCannotAdjust(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 71 * 60000
	state := f.snapshot()
	manual := command("manual", state.Revision, "replace")
	manual.Plan.Duration = 60000
	f.apply(manual, "applied")
	c := Command{ID: "cancel", Actor: "A", Device: "clock-mcp", Choice: "cancel", Expected: state.Revision + 1}
	f.apply(c, "invalid")
	result, err := f.s.Adjust(context.Background(), c)
	if err != nil || result.Status != "applied" || result.State.Current == nil || result.State.Current.Plan.Name != "Get dressed" {
		t.Fatalf("resume: %+v %v", result, err)
	}
}

func TestFixedDepartureCannotExtend(t *testing.T) {
	f := setup(t)
	c := command("departure", 0, "start")
	c.Plan = Plan{Name: "Leave", Deadline: f.now + 60000}
	f.apply(c, "applied")
	extend := Command{ID: "extend", Actor: "A", Device: "clock-mcp", Choice: "extend", Expected: 1, Plan: Plan{Duration: 60000}}
	result, err := f.s.Adjust(context.Background(), extend)
	if err != nil || result.Status != "invalid" || result.State.Current.Ends != c.Plan.Deadline {
		t.Fatalf("fixed departure: %+v %v", result, err)
	}
}

func TestVoiceProtectsUpcomingRoutine(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 60 * 60000
	c := command("voice", f.snapshot().Revision, "start")
	c.Device = "clock-voice"
	c.Plan.Duration = 11 * 60000
	f.apply(c, "overlap")
}
