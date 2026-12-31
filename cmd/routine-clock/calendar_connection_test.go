package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const parentOrigin = "https://clock.example"
const calendarLogin = "parent@example.invalid"
const googleRoute = "/calendar/google"

type googleProvider struct {
	refreshes, lists            int
	rejectToken, rejectCalendar bool
}

func (g *googleProvider) RoundTrip(r *http.Request) (*http.Response, error) {
	reply := func(code int, body string) (*http.Response, error) {
		h := make(http.Header)
		h.Set("Content-Type", "application/json")
		return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	switch r.URL.Host {
	case "oauth2.googleapis.com":
		g.refreshes++
		return reply(200, fmt.Sprintf(`{"access_token":"access-%d","token_type":"Bearer","expires_in":3600,"scope":"https://www.googleapis.com/auth/calendar.events.readonly"}`, g.refreshes))
	case "www.googleapis.com":
		g.lists++
		if g.rejectCalendar {
			return reply(404, "private upstream error")
		}
		if g.rejectToken {
			g.rejectToken = false
			return reply(401, "expired")
		}
		if r.Header.Get("Authorization") != fmt.Sprintf("Bearer access-%d", g.refreshes) {
			return reply(401, "stale")
		}
		return reply(200, `{"items":[{"id":"e1","summary":"Private title","status":"confirmed","start":{"dateTime":"2027-01-04T07:10:00+08:00"},"end":{"dateTime":"2027-01-04T07:30:00+08:00"}}]}`)
	}
	return nil, fmt.Errorf("unexpected host")
}

func grantForm() url.Values {
	return url.Values{"action": {"connect"}, "client_id": {"1234-abc.apps.googleusercontent.com"}, "client_secret": {"test-secret"}, "refresh_token": {"refresh-private"}, "calendar_id": {"family@example.invalid"}}
}
func privateClock(t *testing.T, db string) (http.Handler, func()) {
	t.Helper()
	for _, name := range []string{"ROUTINE_GOOGLE_ACCESS_TOKEN", "ROUTINE_GOOGLE_CALENDAR_ID", "ROUTINE_PLANNER_SOCKET", "ROUTINE_TABLETS_FILE"} {
		t.Setenv(name, "")
	}
	h, stop, err := parentHandler(db, parentOrigin, []string{calendarLogin}, func() time.Time { return time.Date(2027, 1, 3, 23, 0, 0, 0, time.UTC) }, "display-only")
	if err != nil {
		t.Fatal(err)
	}
	return h, stop
}
func googleRequest(path string, form url.Values) *http.Request {
	method := "GET"
	if form != nil {
		method = "POST"
	}
	r := httptest.NewRequest(method, parentOrigin+path, strings.NewReader(form.Encode()))
	r.Header.Set("Tailscale-User-Login", calendarLogin)
	r.Header.Set("Origin", parentOrigin)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}
func clockResponse(t *testing.T, h http.Handler, r *http.Request, want int) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s expected %d got %d", r.URL.Path, want, w.Code)
	}
	body := w.Body.String()
	for _, secret := range []string{"test-secret", "refresh-private", "access-", "family@example.invalid", "private upstream error"} {
		if strings.Contains(body, secret) {
			t.Fatal("Google connection detail disclosed")
		}
	}
	return body
}

func TestPrivateCalendarConnection(t *testing.T) {
	upstream := &googleProvider{}
	original := http.DefaultTransport
	http.DefaultTransport = upstream
	t.Cleanup(func() { http.DefaultTransport = original })
	db := filepath.Join(t.TempDir(), "clock.db")
	h, stop := privateClock(t, db)
	defer stop()
	page := func() string { return clockResponse(t, h, googleRequest("/calendar", nil), 200) }
	connect := func(code int) { clockResponse(t, h, googleRequest(googleRoute, grantForm()), code) }
	if !strings.Contains(page(), "Calendar import is off") || upstream.lists != 0 {
		t.Fatal("unexpected source")
	}
	connect(204)
	if !strings.Contains(page(), "Private title") || !strings.Contains(page(), "Disconnect Google Calendar") || upstream.refreshes != 1 {
		t.Fatal("missing live connection")
	}
	upstream.rejectToken = true
	if !strings.Contains(page(), "Private title") || upstream.refreshes != 2 {
		t.Fatal("no recovery from 401")
	}
	upstream.rejectCalendar = true
	connect(502)
	upstream.rejectCalendar = false
	stop()
	h, stop = privateClock(t, db)
	defer stop()
	if !strings.Contains(page(), "Private title") {
		t.Fatal("lost connection after restart")
	}
	clockResponse(t, h, googleRequest(googleRoute, url.Values{"action": {"disconnect"}}), 303)
	before := upstream.lists
	if !strings.Contains(page(), "Calendar import is off") || upstream.lists != before {
		t.Fatal("disconnect failed")
	}
}

func TestPrivateCalendarGuards(t *testing.T) {
	h, stop := privateClock(t, filepath.Join(t.TempDir(), "clock.db"))
	defer stop()
	for name, value := range map[string]string{"Origin": "https://other.invalid", "Tailscale-User-Login": "not-parent", "Tailscale-Funnel-Request": "1", "Authorization": "Bearer display-only"} {
		r := googleRequest(googleRoute, grantForm())
		r.Header.Set(name, value)
		clockResponse(t, h, r, 403)
	}
	dup := grantForm()
	dup.Add("calendar_id", "another")
	clockResponse(t, h, googleRequest(googleRoute, dup), 400)
	clockResponse(t, h, googleRequest(googleRoute, nil), 405)
	clockResponse(t, h, googleRequest(googleRoute+"?extra=1", grantForm()), 400)
}
