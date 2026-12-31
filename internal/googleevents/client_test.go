package googleevents

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type fakeGoogle func(*http.Request) (*http.Response, error)

func (f fakeGoogle) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
}

var monday = time.Date(2027, 1, 4, 0, 0, 0, 0, time.FixedZone("HKT", 8*3600))
var nextMonday = monday.AddDate(0, 0, 7)

const (
	fakeToken  = "private-token"
	calendarID = "private#calendar@example.invalid"
	allDay     = `{"id":"private-id","status":"confirmed","summary":"Holiday","start":{"date":"2027-01-04"},"end":{"date":"2027-01-06"}}`
	timed      = `{"id":"instance","status":"confirmed","summary":"Appointment","start":{"dateTime":"2027-01-06T18:30:00+09:00"},"end":{"dateTime":"2027-01-06T10:30:00Z"}}`
)

func TestListPages(t *testing.T) {
	var calls int
	google := fakeGoogle(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != "www.googleapis.com" || r.URL.Path != "/calendar/v3/calendars/"+calendarID+"/events" || r.URL.Fragment != "" {
			t.Fatal("unexpected target")
		}
		if r.Header.Get("Authorization") != "Bearer "+fakeToken || strings.Contains(r.URL.String(), fakeToken) {
			t.Fatal("unexpected credentials")
		}
		q := r.URL.Query()
		for name, want := range map[string]string{
			"timeMin": "2027-01-04T00:00:00+08:00", "timeMax": "2027-01-11T00:00:00+08:00", "timeZone": "Asia/Hong_Kong",
			"singleEvents": "true", "showDeleted": "true", "orderBy": "startTime", "maxResults": "250",
			"fields": "nextPageToken,items(id,status,summary,start(date,dateTime),end(date,dateTime))",
		} {
			if q.Get(name) != want {
				t.Fatalf("unexpected %s", name)
			}
		}
		switch calls {
		case 1:
			if q.Has("pageToken") {
				t.Fatal("unexpected page token")
			}
			return reply(200, `{"nextPageToken":"private+/=&","items":[{"status":"tentative"},`+allDay+`]}`)
		case 2:
			if q.Get("pageToken") != "private+/=&" {
				t.Fatal("missing page token")
			}
			return reply(200, `{"items":[`+timed+`]}`)
		default:
			t.Fatal("extra page")
			return nil, nil
		}
	})
	events, err := list(t.Context(), fakeToken, calendarID, monday.UTC(), nextMonday.UTC(), google)
	if err != nil || len(events) != 2 || calls != 2 {
		t.Fatalf("events=%d calls=%d err=%v", len(events), calls, err)
	}
	day, meeting := events[0], events[1]
	wantKey := fmt.Sprintf("%x", sha256.Sum256([]byte(calendarID+"\x00private-id")))
	if day.Key != wantKey || day.Title != "Holiday" || !day.AllDay || day.Start.Location().String() != "Asia/Hong_Kong" || !day.Start.Equal(monday) || !day.End.Equal(monday.AddDate(0, 0, 2)) {
		t.Fatal("bad all-day event")
	}
	if meeting.AllDay || meeting.Title != "Appointment" || !meeting.Start.Equal(time.Date(2027, 1, 6, 9, 30, 0, 0, time.UTC)) || meeting.End.Sub(meeting.Start) != time.Hour {
		t.Fatal("bad timed event")
	}
}

func TestKeyScope(t *testing.T) {
	read := func(calendar, title string) string {
		google := fakeGoogle(func(*http.Request) (*http.Response, error) {
			return reply(200, `{"items":[`+strings.Replace(allDay, "Holiday", title, 1)+`]}`)
		})
		items, err := list(t.Context(), fakeToken, calendar, monday, nextMonday, google)
		if err != nil || len(items) != 1 {
			t.Fatal("bad result")
		}
		return items[0].Key
	}
	first := read("primary", "Old")
	if first != read("primary", "New") || first == read("other", "Old") {
		t.Fatal("unstable or unscoped key")
	}
}

func TestInvalidRequest(t *testing.T) {
	google := fakeGoogle(func(*http.Request) (*http.Response, error) { t.Fatal("sent invalid request"); return nil, nil })
	for _, tc := range []struct {
		token, calendar string
		from, until     time.Time
	}{
		{"", calendarID, monday, nextMonday}, {fakeToken, "", monday, nextMonday}, {fakeToken, "..", monday, nextMonday},
		{fakeToken, "https://private.invalid", monday, nextMonday}, {fakeToken, calendarID, monday, monday},
		{fakeToken, calendarID, monday, nextMonday.AddDate(0, 0, 1)}, {fakeToken, calendarID, monday.Add(time.Hour), nextMonday.Add(time.Hour)},
	} {
		data, err := list(t.Context(), tc.token, tc.calendar, tc.from, tc.until, google)
		requireFailure(t, data, err)
	}
}

func requireFailure(t *testing.T, data []Event, err error) {
	t.Helper()
	if data != nil || err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("expected sanitized failure without partial data")
	}
}

func TestRejectBadPages(t *testing.T) {
	for name, body := range map[string]string{
		"malformed": "private", "no items": "{}", "null": "null", "oversized": strings.Repeat(" ", 1<<20) + `{"items":[]}`,
		"bad time":       `{"items":[` + strings.Replace(allDay, "2027-01-04", "private-date", 1) + `]}`,
		"missing offset": `{"items":[` + strings.Replace(timed, "+09:00", "", 1) + `]}`,
		"reverse":        `{"items":[` + strings.Replace(allDay, "2027-01-06", "2027-01-03", 1) + `]}`,
		"mixed":          `{"items":[` + strings.Replace(allDay, `"date":"2027-01-06"`, `"dateTime":"2027-01-06T00:00:00Z"`, 1) + `]}`,
		"no id":          `{"items":[` + strings.Replace(allDay, "private-id", "", 1) + `]}`,
		"duplicate":      `{"items":[` + allDay + "," + allDay + `]}`,
	} {
		t.Run(name, func(t *testing.T) {
			google := fakeGoogle(func(*http.Request) (*http.Response, error) { return reply(200, body) })
			data, err := list(t.Context(), fakeToken, calendarID, monday, nextMonday, google)
			requireFailure(t, data, err)
		})
	}
}

func TestFailClosed(t *testing.T) {
	for mode, max := range map[string]int{"redirect": 1, "cycle": 2, "endless": 8, "transport": 2, "denied": 2} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			google := fakeGoogle(func(*http.Request) (*http.Response, error) {
				calls++
				if calls > max {
					t.Fatal("unexpected request")
				}
				if mode == "redirect" {
					resp, _ := reply(302, "private")
					resp.Header.Set("Location", "https://other.invalid")
					return resp, nil
				}
				if calls == 1 {
					return reply(200, `{"items":[`+allDay+`],"nextPageToken":"private-page"}`)
				}
				switch mode {
				case "transport":
					return nil, errors.New("private network detail")
				case "denied":
					return reply(403, "private")
				case "cycle":
					return reply(200, `{"items":[],"nextPageToken":"private-page"}`)
				default:
					return reply(200, fmt.Sprintf(`{"items":[],"nextPageToken":"private-%d"}`, calls))
				}
			})
			data, err := list(context.Background(), fakeToken, calendarID, monday, nextMonday, google)
			requireFailure(t, data, err)
			if calls != max {
				t.Fatalf("got %d calls, want %d", calls, max)
			}
		})
	}
}

func TestProviderTimeBudget(t *testing.T) {
	transport := fakeGoogle(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) > 6*time.Second {
			t.Fatal("no time left to redraw calendar after a failed POST verification")
		}
		return reply(200, `{"items":[]}`)
	})
	if _, err := list(t.Context(), fakeToken, calendarID, monday, nextMonday, transport); err != nil {
		t.Fatal(err)
	}
}

func TestCancellationOnlyRetainsScopedKey(t *testing.T) {
	want := Event{Key: fmt.Sprintf("%x", sha256.Sum256([]byte(calendarID+"\x00private-id"))), Cancelled: true}
	for _, item := range []string{
		`{"id":"private-id","status":"cancelled"}`,
		strings.Replace(allDay, "confirmed", "cancelled", 1),
	} {
		google := fakeGoogle(func(*http.Request) (*http.Response, error) { return reply(200, `{"items":[`+item+`]}`) })
		events, err := list(t.Context(), fakeToken, calendarID, monday, nextMonday, google)
		if err != nil || len(events) != 1 || events[0] != want {
			t.Fatal("expected only scoped key and cancellation flag")
		}
	}
}

func TestRejectAmbiguousCancellation(t *testing.T) {
	const deleted = `{"id":"private-id","status":"cancelled"}`
	for _, items := range []string{
		`{"status":"cancelled"}`, deleted + "," + deleted, allDay + "," + deleted,
	} {
		google := fakeGoogle(func(*http.Request) (*http.Response, error) { return reply(200, `{"items":[`+items+`]}`) })
		data, err := list(t.Context(), fakeToken, calendarID, monday, nextMonday, google)
		requireFailure(t, data, err)
	}
}
