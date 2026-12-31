package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type calendarStub struct{ calls int }

func (g *calendarStub) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != "GET" || r.URL.Host != "www.googleapis.com" || r.Header.Get("Authorization") != "Bearer fake-google-access" {
		return nil, fmt.Errorf("unexpected request")
	}
	g.calls++
	data := `{"items":[{"id":"private-id","summary":"Private event","status":"confirmed","start":{"dateTime":"2027-01-04T07:10:00+08:00"},"end":{"dateTime":"2027-01-04T07:30:00+08:00"}}]}`
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
}

func TestCalendarProviderToChild(t *testing.T) {
	t.Setenv("ROUTINE_GOOGLE_CALENDAR_ID", "chosen")
	t.Setenv("ROUTINE_GOOGLE_ACCESS_TOKEN", "fake-google-access")
	source := &calendarStub{}
	original := http.DefaultTransport
	http.DefaultTransport = source
	t.Cleanup(func() { http.DefaultTransport = original })
	now := time.Date(2027, 1, 3, 23, 0, 0, 0, time.UTC)
	const origin = "https://clock.example"
	const login = "parent@example.invalid"
	h, close, err := parentHandler(filepath.Join(t.TempDir(), "clock.sqlite"), origin, []string{login}, func() time.Time { return now }, "display-secret")
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	visit := func(path, actor string, form url.Values, want int) string {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
		}
		r := httptest.NewRequest(method, origin+path, strings.NewReader(form.Encode()))
		r.Header.Set("Tailscale-User-Login", actor)
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if path == "/v1/display" {
			r.Header.Set("Authorization", "Bearer display-secret")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s want %d got %d", path, want, w.Code)
		}
		return w.Body.String()
	}
	visit("/calendar", "other", nil, 403)
	if source.calls != 0 {
		t.Fatal("unauthorized read reached Google")
	}
	page := visit("/calendar", login, nil, 200)
	if !strings.Contains(page, "Private event") || strings.Contains(page, "private-id") {
		t.Fatal("unexpected event metadata")
	}
	fields := url.Values{"action": {"calendar"}, "label": {"Swim"}}
	for _, field := range []string{"revision", "key", "start", "end"} {
		value := regexp.MustCompile(`name="` + field + `" value="([^"]+)"`).FindStringSubmatch(page)
		if len(value) != 2 {
			t.Fatal(field)
		}
		fields.Set(field, value[1])
	}
	visit("/calendar", login, fields, 303)
	now = now.Add(15 * time.Minute)
	for _, body := range []string{visit("/planner", login, nil, 200), visit("/v1/display", "", nil, 200)} {
		if !strings.Contains(body, "Swim") || strings.Contains(body, "Private event") || strings.Contains(body, "private-id") {
			t.Fatal("child label mismatch or title leak")
		}
	}
	if source.calls != 2 {
		t.Fatal(source.calls)
	}
}
