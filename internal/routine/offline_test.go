package routine

import (
	"reflect"
	"testing"
)

func (f *fixture) offline() OfflineWeek {
	f.t.Helper()
	w, err := f.s.Offline(f.t.Context())
	if err != nil {
		f.t.Fatal(err)
	}
	return w
}

func TestOfflineMorning(t *testing.T) {
	f := monday(t)
	f.morning()
	start := f.now + 70*60000
	midnight := f.now - 360*60000
	f.now = start + 15000
	w := f.offline()
	if w.Until != midnight+7*dayMinutes*60000 || w.PlanRevision != 2 || len(w.Slots) != 15 || w.State.Revision != 1 {
		t.Fatal(w)
	}
	want := []OfflineSlot{{"Get dressed", start, start + 15*60000, false}, {"Breakfast", start + 15*60000, start + 35*60000, false}, {"Brush teeth", start + 35*60000, start + 37*60000, false}}
	if !reflect.DeepEqual(w.Slots[:3], want) {
		t.Fatal(w)
	}
	f.now = start + 15*60000
	if x := f.snapshot(); x.Current.Plan.Name != w.Slots[1].Name || x.Current.Ends != w.Slots[1].End {
		t.Fatal(x)
	}
}

func TestOfflineManualQueueRestoresScheduledDeadline(t *testing.T) {
	f := monday(t)
	f.morning()
	f.now += 74 * 60000
	active := f.snapshot()
	play := command("play", active.Revision, "replace")
	play.Plan = Plan{Name: "Play", Duration: 60000}
	current := f.apply(play, "applied")
	queue := command("extra", current.Revision, "queue")
	queue.Plan = Plan{Name: "Extra", Deadline: f.now + 180000}
	f.apply(queue, "applied")
	w := f.offline()
	want := []OfflineSlot{{"Play", f.now, f.now + 60000, false}, {"Extra", f.now + 60000, f.now + 180000, false}, {"Get dressed", f.now + 180000, f.now + 11*60000, false}}
	if len(w.Slots) < 3 || !reflect.DeepEqual(w.Slots[:3], want) {
		t.Fatal(w)
	}
	if f.snapshot().Revision != w.State.Revision {
		t.Fatal("forecast advanced state")
	}
}

func TestOfflineDayOffAndSeventhDay(t *testing.T) {
	f := monday(t)
	f.morning()
	f.addRule(Rule{Date: "2027-01-04"}, "applied")
	f.addRule(Rule{Date: "2027-01-10", Template: "School", End: 1440}, "applied")
	w := f.offline()
	if len(w.Slots) != 15 || w.Slots[0].Start < f.now+24*60*60000 || w.Slots[14].End != w.Until {
		t.Fatal(w)
	}
}
