package routinedisplay

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

func offlineRequest(auth ...string) *http.Request {
	r := request(auth...)
	r.URL.Path = "/v1/offline"
	return r
}

func TestOfflineWeeklyPlan(t *testing.T) {
	store, now := fixture(t)
	monday := time.Date(2027, 1, 4, 0, 0, 0, 0, time.FixedZone("HKT", 8*3600))
	*now = monday.Add(6 * time.Hour)
	h := Offline(store, token, "test-session")
	until := monday.AddDate(0, 0, 7).UnixMilli()
	idle := check(t, h, offlineRequest(bearer), 200)
	want := fmt.Sprintf(`{"version":1,"revision":0,"nowMs":%d,"current":null,"next":null,"instance":"test-session","planRevision":0,"untilMs":%d,"slots":[]}`, now.UnixMilli(), until)
	if idle != want {
		t.Fatalf("idle got %s, want %s", idle, want)
	}
	edits := []routine.PlanChange{
		{Action: "template", Template: routine.Template{Name: "Private school", Steps: []routine.Step{{Name: "Get dressed", Minutes: 15}, {Name: "Breakfast", Minutes: 20}}}},
		{Action: "rule", Index: -1, Rule: routine.Rule{Template: "Private school", Mask: 1, End: 465}},
	}
	for i, edit := range edits {
		edit.Actor = "private-parent@example.invalid"
		edit.Expected = int64(i)
		if got, err := store.ChangePlan(t.Context(), edit); err != nil || got != "applied" {
			t.Fatalf("edit %d %s %v", i, got, err)
		}
	}
	*now = monday.Add(7*time.Hour + 10*time.Minute)
	start := now.UnixMilli()
	breakfast := now.Add(15 * time.Minute).UnixMilli()
	end := now.Add(35 * time.Minute).UnixMilli()
	got := check(t, h, offlineRequest(bearer), 200)
	want = fmt.Sprintf(`{"version":1,"revision":1,"nowMs":%d,"current":{"name":"Get dressed","endsMs":%d},"next":"Breakfast","instance":"test-session","planRevision":2,"untilMs":%d,"slots":[{"name":"Get dressed","startMs":%d,"endsMs":%d},{"name":"Breakfast","startMs":%d,"endsMs":%d}]}`, start, breakfast, until, start, breakfast, breakfast, end)
	if got != want {
		t.Fatalf("plan got %s, want %s", got, want)
	}
}

func TestOfflineReadOnly(t *testing.T) {
	store, _ := fixture(t)
	h := Offline(store, token, "session")
	for _, r := range []*http.Request{offlineRequest(), offlineRequest("Bearer local-command-preview-only"), offlineRequest(bearer, bearer)} {
		check(t, h, r, 401)
	}
	r := offlineRequest(bearer)
	r.Header.Set("Tailscale-Funnel-Request", "true")
	check(t, h, r, 403)
	for _, method := range []string{"POST", "PUT", "DELETE", "HEAD"} {
		r := offlineRequest(bearer)
		r.Method = method
		check(t, h, r, 405)
	}
	check(t, h, request(bearer), 404)
	check(t, Offline(store, "", "session"), offlineRequest("Bearer "), 404)
	store.Close()
	if got := check(t, h, offlineRequest(bearer), 503); strings.Contains(got, "sql") {
		t.Fatal("storage failure leaked")
	}
}

type oversizeWeek struct{}

func (oversizeWeek) Offline(context.Context) (routine.OfflineWeek, error) {
	return routine.OfflineWeek{Slots: []routine.OfflineSlot{{Name: strings.Repeat("A", 2<<20)}}}, nil
}
func TestNoPartialOfflineSnapshot(t *testing.T) {
	got := check(t, Offline(oversizeWeek{}, token, "session"), offlineRequest(bearer), 503)
	if len(got) > 256 || strings.Contains(got, "AAA") {
		t.Fatal("partial snapshot returned")
	}
}

func TestStoriesDisplayWindow(t *testing.T) {
	store, now := fixture(t)
	monday := time.Date(2027, 1, 4, 0, 0, 0, 0, time.FixedZone("HKT", 8*3600))
	*now = monday.Add(18 * time.Hour)
	for i, edit := range []routine.PlanChange{
		{Action: "template", Template: routine.Template{Name: "Bedtime", Steps: []routine.Step{{Name: "Get dressed", Minutes: 5}, {Name: "Stories", Minutes: 0}}}},
		{Action: "rule", Index: -1, Rule: routine.Rule{Template: "Bedtime", Mask: 1, End: 1160}},
	} {
		edit.Actor = "parent@example.invalid"
		edit.Expected = int64(i)
		if status, err := store.ChangePlan(t.Context(), edit); err != nil || status != "applied" {
			t.Fatalf("edit %d %s %v", i, status, err)
		}
	}
	*now = monday.Add(1160 * time.Minute)
	online := check(t, New(store, token), request(bearer), 200)
	cached := check(t, Offline(store, token, "session"), offlineRequest(bearer), 200)
	if strings.Count(online, `"untimed":true`) != 1 || strings.Count(cached, `"untimed":true`) != 2 || !strings.Contains(cached, fmt.Sprintf(`"endsMs":%d`, now.Add(5*time.Minute).UnixMilli())) {
		t.Fatalf("missing display-only flag or window: %s %s", online, cached)
	}
}
