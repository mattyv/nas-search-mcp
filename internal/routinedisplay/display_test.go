package routinedisplay

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const token = "0123456789abcdef0123456789abcdef"
const bearer = "Bearer " + token

func fixture(t *testing.T) (*routine.Store, *time.Time) {
	t.Helper()
	now := time.UnixMilli(1000)
	store, err := routine.Open(filepath.Join(t.TempDir(), "clock.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store, &now
}

func check(t *testing.T, h http.Handler, r *http.Request, status int) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, want %d with no-store", w.Code, status)
	}
	if status == 200 && w.Header().Get("Content-Type") != "application/json" {
		t.Fatal("wrong content type")
	}
	if status == 401 && w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatal("missing bearer challenge")
	}
	return strings.TrimSpace(w.Body.String())
}

func request(auth ...string) *http.Request {
	r := httptest.NewRequest("GET", "https://clock.example/v1/display", nil)
	for _, v := range auth {
		r.Header.Add("Authorization", v)
	}
	return r
}
func TestDisplaySnapshot(t *testing.T) {
	store, now := fixture(t)
	h := New(store, token)
	snapshot := func(want string) {
		t.Helper()
		if got := check(t, h, request(bearer), 200); got != want {
			t.Fatalf("got %s\nwant %s", got, want)
		}
	}
	snapshot(`{"version":1,"revision":0,"nowMs":1000,"current":null,"next":null}`)
	for i, name := range []string{"Get dressed", "Breakfast", "Private later step"} {
		choice := "queue"
		if i == 0 {
			choice = "start"
		}
		cmd := routine.Command{ID: name, Actor: "private@example.net", Device: "secret-device", Expected: int64(i), Choice: choice, Plan: routine.Plan{Name: name, Duration: 60000}}
		result, err := store.Apply(t.Context(), cmd)
		if err != nil || result.Status != "applied" {
			t.Fatal(err, result.Status)
		}
	}
	snapshot(`{"version":1,"revision":3,"nowMs":1000,"current":{"name":"Get dressed","endsMs":61000},"next":"Breakfast"}`)
	*now = now.Add(2 * time.Minute)
	snapshot(`{"version":1,"revision":5,"nowMs":121000,"current":{"name":"Private later step","endsMs":181000},"next":null}`)
	*now = now.Add(time.Minute)
	snapshot(`{"version":1,"revision":6,"nowMs":181000,"current":null,"next":null}`)
}
func TestReadOnlyDevice(t *testing.T) {
	store, _ := fixture(t)
	h := New(store, token)
	for _, r := range []*http.Request{request(), request("Bearer incorrect"), request(token), request("Bearer  " + token), request(bearer, bearer), request(bearer + "x")} {
		r.Header.Set("Tailscale-User-Login", "parent@example.com")
		r.URL.RawQuery = "token=" + token
		check(t, h, r, 401)
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "HEAD"} {
		r := request(bearer)
		r.Method = method
		check(t, h, r, 405)
	}
	r := request(bearer)
	r.Header.Set("Tailscale-Funnel-Request", "true")
	check(t, h, r, 403)
	check(t, New(store, ""), request("Bearer "), 404)
	store.Close()
	if got := check(t, h, request(bearer), 503); strings.Contains(got, "sql") {
		t.Fatal("internal error leaked")
	}
}
