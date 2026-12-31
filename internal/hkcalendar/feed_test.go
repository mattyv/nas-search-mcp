package hkcalendar

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const item = `{"dtstart":["20261225",{"value":"DATE"}],"dtend":["20261226",{"value":"DATE"}],"summary":" Christmas Day "}`
const sample = `{"vcalendar":[{"x-wr-timezone":"Asia/Hong_Kong","vevent":[` + item + `]}]}`

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestOfficialRequest(t *testing.T) {
	calls := 0
	got, err := fetch(t.Context(), transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.String() != "https://www.1823.gov.hk/common/ical/en.json" {
			t.Fatal(r.URL)
		}
		deadline, bounded := r.Context().Deadline()
		if !bounded || time.Until(deadline) > 15*time.Second {
			t.Fatal("unbounded fetch")
		}
		return response(200, "\ufeff"+sample), nil
	}))
	if err != nil || calls != 1 || len(got) != 1 || got["2026-12-25"] != "Christmas Day" {
		t.Fatal(got, calls, err)
	}
}

func TestRejectBadFeed(t *testing.T) {
	for name, body := range map[string]string{
		"empty": `{}`, "empty events": strings.Replace(sample, item, "", 1),
		"malformed": "{", "trailing": sample + "{}",
		"wrong calendar":  strings.Replace(sample, "Asia/Hong_Kong", "America/New_York", 1),
		"impossible date": strings.Replace(sample, "20261225", "20260230", 1),
		"timed":           strings.Replace(sample, "DATE", "DATE-TIME", 1),
		"long event":      strings.Replace(sample, "20261226", "20261227", 1),
		"truncated date":  strings.Replace(sample, `,{"value":"DATE"}`, "", 1),
		"empty label":     strings.Replace(sample, "Christmas Day", "", 1),
		"duplicate":       strings.Replace(sample, item, item+","+item, 1),
		"partial":         strings.Replace(sample, item, item+",{}", 1),
		"invalid utf8":    strings.Replace(sample, "Christmas Day", "\xff", 1),
		"oversized":       sample + strings.Repeat(" ", 1<<20),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := fetch(t.Context(), transport(func(*http.Request) (*http.Response, error) { return response(200, body), nil }))
			if err == nil || got != nil {
				t.Fatal("accepted malformed response", got)
			}
		})
	}
}

func TestRefuseRedirectAndNonSuccess(t *testing.T) {
	for _, status := range []int{302, 206, 503} {
		calls := 0
		got, err := fetch(t.Context(), transport(func(*http.Request) (*http.Response, error) {
			calls++
			if calls > 1 {
				t.Fatal("followed redirect")
			}
			res := response(status, sample)
			res.Header.Set("Location", "https://invalid.example/calendar")
			return res, nil
		}))
		if calls != 1 || got != nil || err == nil {
			t.Fatal(status, calls, got, err)
		}
	}
}
func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := fetch(ctx, transport(func(r *http.Request) (*http.Response, error) { return nil, r.Context().Err() }))
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestLive1823(t *testing.T) {
	if os.Getenv("HKCALENDAR_LIVE") != "1" {
		t.Skip("opt-in network check")
	}
	days, err := Fetch(t.Context())
	if err != nil || len(days) == 0 {
		t.Fatal(err)
	}
	t.Logf("Read %d public holidays", len(days))
}
