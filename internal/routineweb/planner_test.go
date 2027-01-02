package routineweb

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

type plannerFixture struct {
	*recorded
	week   routine.Week
	writes []routine.PlanChange
	status string
}

func (f *plannerFixture) Planner(context.Context) (routine.Week, error) { return f.week, f.failure }
func (f *plannerFixture) ChangePlan(_ context.Context, c routine.PlanChange) (string, error) {
	f.writes = append(f.writes, c)
	return f.status, f.failure
}

func plannerHandler(t *testing.T) (http.Handler, *plannerFixture) {
	t.Helper()
	f := &plannerFixture{recorded: fixture(), status: "applied", week: routine.Week{
		Revision: 9, HolidayCount: 17,
		Templates: []routine.Template{{Name: "Morning <A>", Steps: []routine.Step{{Name: "School & bag", Minutes: 10}}}},
		Rules: []routine.Rule{
			{Template: "Morning <A>", Mask: 5, End: 455, SkipHolidays: true},
			{Date: "2027-01-01"},
		},
		Days: []routine.Day{
			{Date: "2026-12-30", Steps: []routine.Slot{{Name: "School & bag", Start: 445, End: 455}}},
			{Date: "2026-12-31"}, {Date: "2027-01-01", Holiday: "First day <2027>"},
			{Date: "2027-01-02"}, {Date: "2027-01-03"}, {Date: "2027-01-04"}, {Date: "2027-01-05"},
		},
	}}
	h, err := New(f, origin, parents)
	if err != nil {
		t.Fatal(err)
	}
	return h, f
}
func planRequest(form url.Values) *http.Request {
	r := request(parents[1], form)
	r.URL.Path = "/planner"
	return r
}
func TestPlannerView(t *testing.T) {
	h, f := plannerHandler(t)
	contains(t, response(t, h, request(parents[0], nil), 200), `href="/planner"`)
	body := response(t, h, planRequest(nil), 200)
	contains(t, body, "Weekly planner", "Finish time", "Hong Kong", "Morning &lt;A&gt;", "7:25 AM", "7:35 AM", "School &amp; bag", "First day &lt;2027&gt;", "Day off", "1823", "17", "Refresh holidays",
		"School morning", "Get dressed", "Breakfast", "Brush teeth", `value="15"`, `value="20"`, `value="2"`, `name="revision" value="9"`, `name="index" value="0"`, `value="delete-rule"`, `value="delete-template"`, `name="viewport"`)
	for _, day := range f.week.Days {
		contains(t, body, `datetime="`+day.Date+`"`)
	}
	if len(f.writes) != 0 {
		t.Fatal("view mutated planner")
	}
	if strings.Contains(response(t, fixture().handler(t), request(parents[0], nil), 200), "planner") {
		t.Error("planner link without service")
	}
	response(t, fixture().handler(t), planRequest(nil), 404)
}
func TestFirstTemplate(t *testing.T) {
	h, f := plannerHandler(t)
	f.week = routine.Week{}
	body := response(t, h, planRequest(nil), 200)
	contains(t, body, "School morning", "Get dressed", "Breakfast", "Brush teeth", "Save template")
	if strings.Count(body, `name="step"`) != 12 || strings.Count(body, `name="minutes"`) != 12 {
		t.Fatal("need twelve editable rows")
	}
}
func TestPlanWrites(t *testing.T) {
	h, f := plannerHandler(t)
	cases := []struct {
		form   string
		change routine.PlanChange
	}{
		{"action=template&template=School+morning&step=Get+dressed&minutes=15&step=&minutes=&step=Breakfast&minutes=20&step=Brush+teeth&minutes=2", routine.PlanChange{Action: "template", Template: routine.Template{Name: "School morning", Steps: []routine.Step{{Name: "Get dressed", Minutes: 15}, {Name: "Breakfast", Minutes: 20}, {Name: "Brush teeth", Minutes: 2}}}}},
		{"action=rule&index=-1&template=School+morning&day=1&day=4&day=64&time=07:45&skip=on", routine.PlanChange{Action: "rule", Index: -1, Rule: routine.Rule{Template: "School morning", Mask: 69, End: 465, SkipHolidays: true}}},
		{"action=rule&index=0&template=Morning&date=2027-01-02&time=00:00", routine.PlanChange{Action: "rule", Index: 0, Rule: routine.Rule{Template: "Morning", Date: "2027-01-02", End: 1440}}},
		{"action=rule&index=-1&date=2027-01-02&template=&time=07:45", routine.PlanChange{Action: "rule", Index: -1, Rule: routine.Rule{Date: "2027-01-02"}}},
		{"action=delete-template&template=Morning", routine.PlanChange{Action: "delete-template", Template: routine.Template{Name: "Morning"}}},
		{"action=delete-rule&index=1", routine.PlanChange{Action: "delete-rule", Index: 1}},
		{"action=holidays", routine.PlanChange{Action: "holidays"}},
	}
	for i, c := range cases {
		form, err := url.ParseQuery("revision=9&actor=forged&" + c.form)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, planRequest(form))
		if w.Code != 303 || !strings.HasPrefix(w.Header().Get("Location"), "/planner") {
			t.Fatalf("case %d got %d %s", i, w.Code, w.Header().Get("Location"))
		}
		c.change.Expected = 9
		c.change.Actor = parents[1]
		if len(f.writes) != i+1 || !reflect.DeepEqual(c.change, f.writes[i]) {
			t.Fatalf("case %d want %#v, got %#v", i, c.change, f.writes)
		}
	}
	if len(f.calls) != 0 {
		t.Fatal("changed a live timer")
	}
}
func TestPlannerAccessAndValidation(t *testing.T) {
	h, f := plannerHandler(t)
	form := url.Values{"action": {"holidays"}, "revision": {"9"}}
	r := planRequest(form)
	r.Header.Del("Tailscale-User-Login")
	response(t, h, r, 403)
	r = planRequest(form)
	r.Header.Set("Origin", "https://other.invalid")
	response(t, h, r, 403)
	r = planRequest(form)
	r.Header.Set("Content-Type", "application/json")
	response(t, h, r, 415)
	for _, args := range []string{
		"action=unknown", "action=holidays&revision=999", "action=template&template=School&step=A", "action=template&template=School&step=&minutes=20",
		"action=template&template=School" + strings.Repeat("&step=A&minutes=1", 13),
		"action=rule&template=Morning&index=-1&day=3&time=07:15", "action=rule&template=Morning&index=0&day=1&day=1&time=07:15",
		"action=rule&template=Morning&index=0&day=1&date=2027-01-01&time=07:15",
		"action=rule&template=Morning&index=0&date=2027-02-30&time=07:15",
		"action=rule&template=Morning&index=0&day=1&time=25:15",
		"action=delete-rule&index=-1", "action=delete-rule&index=0&index=1",
	} {
		values, _ := url.ParseQuery("revision=9&" + args)
		response(t, h, planRequest(values), 400)
	}
	if len(f.writes) != 0 {
		t.Fatal("malformed planner edit reached service")
	}
}
func TestPlannerFailure(t *testing.T) {
	h, f := plannerHandler(t)
	form := url.Values{"action": {"holidays"}, "revision": {"8"}}
	f.status = "stale"
	contains(t, response(t, h, planRequest(form), 409), "changed", `name="revision" value="9"`)
	f.status = "active"
	contains(t, response(t, h, planRequest(form), 409), "ends")
	f.status = "invalid"
	contains(t, response(t, h, planRequest(form), 400), "overlap")
	f.status = "unavailable"
	contains(t, response(t, h, planRequest(form), 503), "1823")
	f.failure = errors.New("private detail")
	if strings.Contains(response(t, h, planRequest(nil), 503), "private detail") {
		t.Fatal("leaked error")
	}
}

func TestSchoolMorningRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 30, 6, 0, 0, 0, hongKong)
	store, err := routine.Open(filepath.Join(t.TempDir(), "planner.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h, err := New(store, origin, parents)
	if err != nil {
		t.Fatal(err)
	}
	submit := func(raw string) {
		t.Helper()
		form, err := url.ParseQuery(raw)
		if err != nil {
			t.Fatal(err)
		}
		response(t, h, planRequest(form), 303)
	}
	submit("revision=0&action=template&template=School+morning&step=Get+dressed&minutes=15&step=Breakfast&minutes=20&step=Brush+teeth&minutes=2")
	submit("revision=1&action=rule&index=-1&template=School+morning&day=4&time=07:45&skip=on")
	body := response(t, h, planRequest(nil), 200)
	contains(t, body, "7:08 AM", "7:23 AM", "7:43 AM", "7:45 AM")
	if strings.Count(body, `name="template" value="School morning"`) != 1 {
		t.Error("new template could overwrite the saved example by default")
	}
	now = time.Date(2026, 12, 30, 7, 10, 0, 0, hongKong)
	contains(t, response(t, h, request(parents[0], nil), 200), "Weekly planner", "Get dressed", "13 min", "7:23 AM", "Breakfast")
}

func TestPlannerSchoolCalendar(t *testing.T) {
	h, f := plannerHandler(t)
	f.week.SchoolCount = 91
	f.week.Days[2].SchoolBreak = "Term break <test>"
	f.week.Rules[0].SkipSchool = true
	body := response(t, h, planRequest(nil), 200)
	contains(t, body, "Skip AISHK school breaks", "Skips AISHK breaks", "First day &lt;2027&gt;", "Term break &lt;test&gt;",
		"Australian International School Hong Kong", `href="https://www.aishk.edu.hk/about-aishk/calendar"`, "2026", "2027",
		"25 Jan 2027", "26 Jan", "27 Jan", "Reception", "Prep", "91 dates stored", `value="school"`)
	if strings.Count(body, `name="school"`) != 2 || strings.Count(body, `name="school" checked`) != 1 {
		t.Error("only the existing weekly rule should be checked, with no school field on exceptions")
	}
	if len(f.writes) != 0 {
		t.Fatal("loading the planner triggered a calendar import")
	}
	form := url.Values{"revision": {"9"}, "action": {"school"}}
	response(t, h, planRequest(form), 303)
	if len(f.writes) != 1 || f.writes[0].Action != "school" || f.writes[0].Expected != 9 || f.writes[0].Actor != parents[1] {
		t.Fatal(f.writes)
	}
	f.status = "unavailable"
	contains(t, response(t, h, planRequest(form), 503), "Could not verify the AISHK calendar", "Saved dates are unchanged")
}

func TestPlannerSchoolRule(t *testing.T) {
	h, f := plannerHandler(t)
	for i, flags := range []string{"", "&school=on", "&skip=on", "&skip=on&school=on"} {
		form, _ := url.ParseQuery("revision=9&action=rule&index=0&template=School&day=4&time=07:45" + flags)
		response(t, h, planRequest(form), 303)
		rule := f.writes[i].Rule
		if rule.SkipSchool != strings.Contains(flags, "school") || rule.SkipHolidays != strings.Contains(flags, "skip") {
			t.Fatalf("flags %q produced %+v", flags, rule)
		}
	}
	for _, args := range []string{"date=2027-01-25&template=School&time=07:45&school=on", "date=2027-01-25&template=&school=on", "day=4&template=School&time=07:45&school=off"} {
		form, _ := url.ParseQuery("revision=9&action=rule&index=-1&" + args)
		response(t, h, planRequest(form), 400)
	}
	if len(f.writes) != 4 {
		t.Fatal("invalid flag reached store")
	}
}

func TestPlannerTemplateValidationPreservesEntries(t *testing.T) {
	h, f := plannerHandler(t)
	form, _ := url.ParseQuery("revision=9&action=template&template=Evening&step=Read&minutes=10&step=Wash&minutes=5&step=&minutes=2")
	body := response(t, h, planRequest(form), 400)
	contains(t, body, "Weekly planner", `role="alert"`, "Step 3 needs both an activity and minutes, or neither.", `value="Evening"`, `value="Read"`, `value="10"`, `value="Wash"`, `value="5"`, `value="2"`, `<details open><summary>New template</summary>`)
	if len(f.writes) != 0 {
		t.Fatal("invalid edit reached store")
	}
}

func TestPlannerExistingTemplateValidationPreservesHiddenRows(t *testing.T) {
	h, f := plannerHandler(t)
	form := url.Values{"revision": {"8"}, "action": {"template"}, "template": {"Morning <A>"}, "step": {"Read", "", "", "", ""}, "minutes": {"10", "", "", "", "3"}}
	body := response(t, h, planRequest(form), 400)
	contains(t, body, "Step 5 needs both an activity and minutes, or neither.", `<details open><summary>Morning &lt;A&gt;`, `<details class="extra" open>`, `value="3"`, `name="revision" value="8"`)
	if len(f.writes) != 0 {
		t.Fatal("invalid edit reached store")
	}
}

func TestUntimedTemplateEditor(t *testing.T) {
	h, _ := plannerHandler(t)
	body := response(t, h, planRequest(nil), 200)
	contains(t, body, `name="minutes" min="0"`, "Enter 0", "5 minutes", "without a countdown")
}

func TestUntimedStoriesPlanner(t *testing.T) {
	now := time.Date(2026, 12, 30, 6, 0, 0, 0, hongKong)
	store, err := routine.Open(filepath.Join(t.TempDir(), "planner.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	h, err := New(store, origin, parents)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"revision=0&action=template&template=Bedtime&step=Get+dressed&minutes=5&step=Stories&minutes=0",
		"revision=1&action=rule&index=-1&template=Bedtime&day=4&time=19:20",
	} {
		form, err := url.ParseQuery(raw)
		if err != nil {
			t.Fatal(err)
		}
		response(t, h, planRequest(form), 303)
	}
	contains(t, response(t, h, planRequest(nil), 200), `value="0" aria-label="Minutes"`, "7:15 PM – 7:20 PM", "7:20 PM · Untimed")
	now = time.Date(2026, 12, 30, 19, 18, 0, 0, hongKong)
	contains(t, response(t, h, request(parents[0], nil), 200), "Stories <span>Untimed", "2 min left")
	now = now.Add(3 * time.Minute)
	body := response(t, h, request(parents[0], nil), 200)
	contains(t, body, "Stories", "Untimed")
	if strings.Contains(body, "min left") || strings.Contains(body, "Ends ") {
		t.Fatal("untimed step shows a deadline")
	}
	now = now.Add(4 * time.Minute)
	contains(t, response(t, h, request(parents[0], nil), 200), "No activity running")
}
