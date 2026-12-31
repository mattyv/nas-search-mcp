package googleevents

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type grantTransport func(*http.Request) (*http.Response, error)

func (f grantTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestGrantConnectAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	c.transport = grantTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","expires_in":3600,"scope":"https://www.googleapis.com/auth/calendar.events.readonly"}`)), Header: make(http.Header)}, nil
	})
	g := Grant{ClientID: "id", ClientSecret: "secret", RefreshToken: "refresh", CalendarID: "calendar"}
	if err := c.Connect(context.Background(), g); err != nil {
		t.Fatal(err)
	}
	token, calendar, err := c.Credentials(context.Background())
	if err != nil || token != "access" || calendar != "calendar" {
		t.Fatalf("credentials: %q %q %v", token, calendar, err)
	}
	restarted := NewConnection(path)
	restarted.transport = c.transport
	if !restarted.Enabled() {
		t.Fatal("grant did not survive restart")
	}
	if _, _, err := restarted.Credentials(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := restarted.Disconnect(); err != nil {
		t.Fatal(err)
	}
	if restarted.Enabled() {
		t.Fatal("grant survived disconnect")
	}
}

func TestGrantRefusalPreservesPreviousConnection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	scope := calendarScope
	c.transport = grantTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","expires_in":3600,"scope":"` + scope + `"}`)), Header: make(http.Header)}, nil
	})
	old := Grant{ClientID: "id", ClientSecret: "secret", RefreshToken: "refresh", CalendarID: "old"}
	if err := c.Connect(context.Background(), old); err != nil {
		t.Fatal(err)
	}
	replacement := old
	replacement.CalendarID = "new"
	if err := c.ConnectChecked(context.Background(), replacement, func(context.Context, string, string) error { return errors.New("denied") }); err == nil {
		t.Fatal("accepted failed check")
	}
	_, calendar, err := c.Credentials(context.Background())
	if err != nil || calendar != "old" {
		t.Fatalf("old connection lost: %q %v", calendar, err)
	}
	scope = "other"
	if err := c.Connect(context.Background(), replacement); err == nil {
		t.Fatal("accepted wrong scope")
	}
	if _, calendar, err = c.Credentials(context.Background()); err != nil || calendar != "old" {
		t.Fatalf("old connection lost: %q %v", calendar, err)
	}
	replacement.CalendarID = "primary"
	if err := c.Connect(context.Background(), replacement); err == nil {
		t.Fatal("accepted primary alias")
	}
}
func TestGrantRotationAndInvalidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	now := time.Unix(1000, 0)
	c.now = func() time.Time { return now }
	calls := 0
	c.transport = grantTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != tokenEndpoint {
			t.Errorf("unexpected endpoint %s", r.URL)
		}
		r.ParseForm()
		if calls > 1 && r.Form.Get("refresh_token") != "rotated" {
			t.Error("rotation not saved")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","refresh_token":"rotated","expires_in":120,"scope":"` + calendarScope + `"}`)), Header: make(http.Header)}, nil
	})
	if err := c.Connect(context.Background(), Grant{"id", "secret", "refresh", "calendar"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Credentials(context.Background()); err != nil || calls != 1 {
		t.Fatalf("cache: %d %v", calls, err)
	}
	c.Invalidate("other")
	if _, _, err := c.Credentials(context.Background()); err != nil || calls != 1 {
		t.Fatalf("unrelated invalidation: %d %v", calls, err)
	}
	now = now.Add(61 * time.Second)
	if _, _, err := c.Credentials(context.Background()); err != nil || calls != 2 {
		t.Fatalf("refresh: %d %v", calls, err)
	}
	c.Invalidate("access")
	if _, _, err := c.Credentials(context.Background()); err != nil || calls != 3 {
		t.Fatalf("invalidation: %d %v", calls, err)
	}
}
func TestGrantStorageRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	path := filepath.Join(dir, "grant")
	if err := os.WriteFile(target, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	c := NewConnection(path)
	c.transport = grantTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","expires_in":3600,"scope":"` + calendarScope + `"}`)), Header: make(http.Header)}, nil
	})
	if c.Enabled() {
		t.Fatal("accepted symlink")
	}
	if err := c.Connect(context.Background(), Grant{"id", "secret", "refresh", "calendar"}); err == nil {
		t.Fatal("replaced symlink")
	}
	data, _ := os.ReadFile(target)
	if string(data) != "untouched" {
		t.Fatal("modified symlink target")
	}
}

func TestGrantRejectsMalformedValues(t *testing.T) {
	good := Grant{"id", "secret", "refresh", "calendar"}
	cases := []Grant{{" id", "secret", "refresh", "calendar"}, {"id", "secret ", "refresh", "calendar"}, {"id", "secret", "ref resh", "calendar"}, {"id", "secret", "refresh", " calendar"}, {"id", "secret", "refresh", "PRIMARY"}, {"id", "secret", strings.Repeat("x", tokenLimit), "calendar"}}
	for _, g := range cases {
		if validGrant(g) && (len(g.RefreshToken) < tokenLimit || writeGrant(filepath.Join(t.TempDir(), "grant"), g) == nil) {
			t.Errorf("accepted malformed grant: %#v", Grant{g.ClientID, g.ClientSecret, "redacted", g.CalendarID})
		}
	}
	if !validGrant(good) {
		t.Fatal("rejected valid grant")
	}
}
func TestGrantCacheTracksStoredGrant(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	calls := 0
	c.transport = grantTransport(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","expires_in":3600,"scope":"` + calendarScope + `"}`)), Header: make(http.Header)}, nil
	})
	g := Grant{"id", "secret", "refresh", "calendar"}
	if err := c.Connect(context.Background(), g); err != nil {
		t.Fatal(err)
	}
	g.RefreshToken = "changed"
	if err := writeGrant(path, g); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Credentials(context.Background()); err != nil || calls != 2 {
		t.Fatalf("used stale token: calls=%d err=%v", calls, err)
	}
}

func TestGrantConcurrentRefreshIsShared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	calls := 0
	c.transport = grantTransport(func(*http.Request) (*http.Response, error) {
		calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","expires_in":3600,"scope":"` + calendarScope + `"}`)), Header: make(http.Header)}, nil
	})
	if err := c.Connect(context.Background(), Grant{"id", "secret", "refresh", "calendar"}); err != nil {
		t.Fatal(err)
	}
	c.Invalidate("access")
	var group sync.WaitGroup
	for i := 0; i < 20; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if _, _, err := c.Credentials(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	group.Wait()
	if calls != 2 {
		t.Fatalf("refresh calls = %d", calls)
	}
}

func TestMalformedRotationPreservesGrant(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grant")
	c := NewConnection(path)
	old := Grant{ClientID: "id", ClientSecret: "secret", RefreshToken: "old", CalendarID: "calendar"}
	if err := writeGrant(path, old); err != nil {
		t.Fatal(err)
	}
	c.transport = grantTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"access_token":"access","refresh_token":"bad token","expires_in":3600,"scope":"` + calendarScope + `"}`))}, nil
	})
	if _, _, err := c.Credentials(context.Background()); err == nil {
		t.Error("accepted malformed rotation")
	}
	if saved, err := readGrant(path); err != nil || saved != old {
		t.Error("lost prior grant")
	}
}
