package routine

import (
	"slices"
	"testing"
	"time"
)

func TestUntimedStories(t *testing.T) {
	f := monday(t)
	const bedtime = 20 * 60
	f.save(Template{"Bedtime", []Step{{"Teeth", 5}, {"Get dressed", 5}, {"Stories", 0}}})
	f.addRule(Rule{Template: "Bedtime", Mask: 1, End: bedtime}, "applied")
	f.s.Close()
	f.open()
	want := []Slot{
		{"Teeth", bedtime - 10, bedtime - 5, false},
		{"Get dressed", bedtime - 5, bedtime, false},
		{"Stories", bedtime, bedtime + 5, true},
	}
	if day := f.week().Days[0]; !slices.Equal(day.Steps, want) {
		t.Fatal(day)
	}

	anchor := hongKongDay(f.now).Add(bedtime * time.Minute).UnixMilli()
	end := anchor + (5 * time.Minute).Milliseconds()
	stories := OfflineSlot{"Stories", anchor, end, true}
	f.now = anchor - 1
	before := f.offline()
	if len(before.Slots) != 2 || before.Slots[0].Untimed || before.Slots[1] != stories {
		t.Fatal(before.Slots)
	}
	if next := before.State.Queue; len(next) != 1 || next[0] != (Plan{Name: "Stories", Deadline: end, Untimed: true}) {
		t.Fatal(next)
	}

	f.now = anchor
	active := f.offline()
	if !slices.Equal(active.Slots, []OfflineSlot{stories}) {
		t.Fatal(active.Slots)
	}
	if current := active.State.Current; current == nil || current.Plan != before.State.Queue[0] || current.Ends != end {
		t.Fatal(current)
	}
	f.s.Close()
	f.open()
	f.now = end - 1
	if current := f.snapshot().Current; current == nil || !current.Plan.Untimed {
		t.Fatal(current)
	}
	f.now = end
	if current := f.snapshot().Current; current != nil {
		t.Fatal(current)
	}
}
