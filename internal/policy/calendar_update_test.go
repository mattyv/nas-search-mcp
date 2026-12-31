package policy

import "testing"

func TestCalendarTracked(t *testing.T) {
	const end = 120_000
	if !CalendarTracked(true, end, end-1) {
		t.Fatal("followed event dropped before its last millisecond")
	}
	if CalendarTracked(true, end, end) || CalendarTracked(true, end, end+1) {
		t.Fatal("expired event still tracked")
	}
	if CalendarTracked(false, end, end-1) {
		t.Fatal("detached event still tracked")
	}
}

func TestCalendarUpdate(t *testing.T) {
	for _, event := range []struct {
		name                                                          string
		follow, live, found, cancelled, sameKind, sameTimes, eligible bool
		want                                                          string
	}{
		{"detached cancellation", false, true, true, true, true, true, true, "keep"},
		{"expired cancellation", true, false, true, true, true, true, true, "keep"},
		{"missing even if marked cancelled", true, true, false, true, true, true, true, "review"},
		{"cancelled despite invalid times", true, true, true, true, false, false, false, "remove"},
		{"changed kind despite same times", true, true, true, false, false, true, true, "review"},
		{"ineligible reschedule", true, true, true, false, true, false, false, "review"},
		{"unchanged", true, true, true, false, true, true, true, "keep"},
		{"new times", true, true, true, false, true, false, true, "move"},
	} {
		t.Run(event.name, func(t *testing.T) {
			got := CalendarUpdate(event.follow, event.live, event.found, event.cancelled, event.sameKind, event.sameTimes, event.eligible)
			if got != event.want {
				t.Fatalf("got %q, want %q", got, event.want)
			}
		})
	}
}
