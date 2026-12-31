package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLocalPreview(t *testing.T) {
	host := "127.0.0.1:18085"
	handler, close, err := demoHandler(host)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	get := func(authority string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://"+authority+"/", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if get("untrusted.example").Code != 403 {
		t.Fatal("accepted foreign host")
	}
	page := get(host)
	if !strings.Contains(page.Body.String(), "Local preview") {
		t.Fatal("missing preview warning")
	}
	if page.Code != 200 {
		t.Fatal(page.Code)
	}
	id := regexp.MustCompile(`name="id" value="([A-Z2-7]+)"`).FindStringSubmatch(page.Body.String())
	if len(id) != 2 {
		t.Fatal("no command ID")
	}
	data := url.Values{"id": {id[1]}, "name": {"Cereal"}, "revision": {"0"}, "choice": {"start"}, "minutes": {"15"}}
	post := func(origin string) int {
		r := httptest.NewRequest("POST", "http://"+host+"/", strings.NewReader(data.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		r.Header.Set("Tailscale-User-Login", "injected")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	if post("https://other.example") != 403 || post("http://"+host) != 303 {
		t.Fatal("wrong origin handling")
	}
	body := get(host).Body.String()
	if !strings.Contains(body, "Cereal") || strings.Contains(body, "injected") {
		t.Fatal("wrong demo identity or state")
	}
}
func TestParentRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 30, 23, 10, 0, 0, time.UTC)
	const origin = "https://clock.example"
	parents := []string{"first@example.net", "second@example.net"}
	db := filepath.Join(t.TempDir(), "routine.sqlite")
	open := func() (http.Handler, func()) {
		h, close, err := parentHandler(db, origin, parents, func() time.Time { return now }, "")
		if err != nil {
			t.Fatal(err)
		}
		return h, close
	}
	h, close := open()
	defer close()
	submit := func(i int, form url.Values, status int) string {
		r := httptest.NewRequest("POST", origin+"/", strings.NewReader(form.Encode()))
		r.Header.Set("Tailscale-User-Login", parents[i])
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("want %d got %d", status, w.Code)
		}
		return w.Body.String()
	}
	depart := url.Values{"id": {strings.Repeat("A", 26)}, "name": {"Leave home"}, "date": {"2026-12-31"}, "time": {"07:45"}, "choice": {"start"}, "revision": {"0"}}
	submit(0, depart, 303)
	play := url.Values{"id": {strings.Repeat("B", 26)}, "name": {"Playtime"}, "minutes": {"15"}, "choice": {"start"}, "revision": {"1"}}
	review := submit(1, play, 409)
	for _, label := range []string{"Leave home", "7:45 AM", "Playtime", "Keep", "Replace", "Queue", parents[0]} {
		if !strings.Contains(review, label) {
			t.Fatalf("missing %q", label)
		}
	}
	play.Set("choice", "queue")
	submit(1, play, 303)
	close()
	h, close = open()
	defer close()
	submit(1, play, 303)
	play.Set("id", strings.Repeat("C", 26))
	play.Set("choice", "replace")
	submit(1, play, 409)
	now = now.Add(36 * time.Minute)
	r := httptest.NewRequest("GET", origin+"/", nil)
	r.Header.Set("Tailscale-User-Login", parents[0])
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	for _, text := range []string{"Playtime", "14 min", parents[1], `name="revision" value="3"`} {
		if !strings.Contains(w.Body.String(), text) {
			t.Fatalf("after restart missing %q", text)
		}
	}
}
