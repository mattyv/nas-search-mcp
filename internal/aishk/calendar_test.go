package aishk

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReviewedDates(t *testing.T) {
	days := reviewedDays()
	if days["2027-04-19"] != "Staff development" {
		t.Errorf("UI already supplies the school name, got %q", days["2027-04-19"])
	}
	for _, date := range strings.Fields("2026-01-21 2026-02-16 2026-02-20 2026-04-21 2026-07-26 2026-10-20 2026-12-18 2026-12-31 2027-01-01 2027-01-24 2027-02-05 2027-02-10 2027-04-19 2027-07-26 2027-09-25 2027-10-10 2027-12-16 2027-12-31") {
		if days[date] == "" {
			t.Errorf("missing school closure %s", date)
		}
	}
	for _, date := range strings.Fields("2025-12-31 2026-01-22 2026-02-23 2026-04-22 2026-07-27 2026-10-12 2026-10-19 2026-10-21 2026-12-17 2027-01-25 2027-01-26 2027-02-04 2027-02-11 2027-03-26 2027-04-20 2027-07-27 2027-10-11 2027-12-15 2028-01-01") {
		if days[date] != "" {
			t.Errorf("unexpected break %s", date)
		}
	}
}

func TestSourceValidation(t *testing.T) {
	const pdf = "%PDF-test"
	const path = "/example.pdf"
	document := source{path, fmt.Sprintf("%x", sha256.Sum256([]byte(pdf)))}
	for _, tc := range []struct {
		page, body string
		status     int
		ok         bool
	}{
		{`<a href="/example.pdf">calendar</a>`, pdf, 200, true},
		{`<a href="/changed.pdf">calendar</a>`, pdf, 200, false},
		{`<a href="/example.pdf">calendar</a>`, pdf + "new", 200, false},
		{`<a href="/example.pdf">calendar</a>`, pdf, 302, false},
		{`<a href="/example.pdf">calendar</a>`, strings.Repeat("a", 2<<20), 200, false},
	} {
		client := transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "www.aishk.edu.hk" || r.URL.Scheme != "https" || r.Method != "GET" {
				t.Fatal(r.URL)
			}
			body, code := tc.body, tc.status
			if r.URL.Path == "/about-aishk/calendar" {
				body, code = tc.page, 200
			} else if r.URL.Path != path {
				t.Fatal(r.URL)
			}
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		days, err := fetch(t.Context(), client, []source{document})
		if (err == nil) != tc.ok || (len(days) > 0) != tc.ok {
			t.Errorf("page=%s status=%d size=%d: got %d days %v", tc.page, tc.status, len(tc.body), len(days), err)
		}
	}
}

func TestLiveSchool(t *testing.T) {
	if os.Getenv("AISHK_LIVE") != "1" {
		t.Skip("manual source check")
	}
	days, err := Fetch(context.Background())
	if err != nil || days["2027-04-19"] == "" {
		t.Fatal(err)
	}
	t.Logf("%d dates verified", len(days))
}
