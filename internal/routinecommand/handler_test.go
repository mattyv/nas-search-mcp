package routinecommand

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const auth = "Bearer local-command-preview-only"
const start = `{"version":1,"instance":"INSTANCE","id":"bfc89806-a6d9-4d9c-bf06-a3e2186783db","expected":0,"choice":"start","name":"Brush teeth","deadlineMs":121000}`

func fixture(t *testing.T) (http.Handler, *time.Time) {
	t.Helper()
	now := time.UnixMilli(1000)
	store, err := routine.Open(filepath.Join(t.TempDir(), "clock.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return New(store), &now
}

func post(body string) *http.Request {
	r := httptest.NewRequest("POST", "/v1/commands", strings.NewReader(body))
	r.Header.Set("Authorization", auth)
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	return r
}
func review() *http.Request {
	r := httptest.NewRequest("GET", "/v1/review", nil)
	r.Header.Set("Authorization", auth)
	return r
}
func check(t *testing.T, h http.Handler, r *http.Request, status int, want string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("got %d, want %d no-store", w.Code, status)
	}
	if status == 200 && (w.Header().Get("Content-Type") != "application/json" || strings.TrimSpace(w.Body.String()) != want) {
		t.Fatalf("got %q, want %q", w.Body.String(), want)
	}
}

func getInstance(t *testing.T, h http.Handler) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, review())
	var state struct{ Instance string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || len(state.Instance) < 26 {
		t.Fatal("missing preview instance")
	}
	return state.Instance
}

func TestDemoInstance(t *testing.T) {
	h, _ := fixture(t)
	other, _ := fixture(t)
	instance := getInstance(t, h)
	if getInstance(t, other) == instance {
		t.Fatal("instance reused across stores")
	}
	check(t, other, post(strings.Replace(start, "INSTANCE", instance, 1)), 409, "")
	check(t, h, post(strings.Replace(start, `"instance":"INSTANCE",`, "", 1)), 400, "")
}

func TestCommandReceiptsAndReview(t *testing.T) {
	h, now := fixture(t)
	instance := getInstance(t, h)
	start := strings.Replace(start, "INSTANCE", instance, 1)
	check(t, h, review(), 200, `{"version":1,"instance":"`+instance+`","revision":0,"nowMs":1000,"current":null}`)
	check(t, h, post(strings.Replace(start, "121000", "1000", 1)), 200, `{"version":1,"status":"invalid","appliedRevision":0}`)
	check(t, h, post(start), 200, `{"version":1,"status":"applied","appliedRevision":1}`)
	*now = now.Add(time.Second)
	check(t, h, post(start), 200, `{"version":1,"status":"replay","appliedRevision":1}`)
	check(t, h, post(strings.Replace(start, "Brush teeth", "Breakfast", 1)), 200, `{"version":1,"status":"reused","appliedRevision":0}`)
	check(t, h, review(), 200, `{"version":1,"instance":"`+instance+`","revision":1,"nowMs":2000,"current":{"name":"Brush teeth","actor":"Tablet parent","startedMs":1000,"endsMs":121000}}`)
	second := strings.NewReplacer("bfc89806", "afc89806", "Brush teeth", "Breakfast", "121000", "180000", `"expected":0`, `"expected":1`).Replace(start)
	check(t, h, post(second), 200, `{"version":1,"status":"conflict","appliedRevision":0}`)
	check(t, h, post(strings.Replace(second, "start", "queue", 1)), 200, `{"version":1,"status":"applied","appliedRevision":2}`)
	*now = time.UnixMilli(121000)
	check(t, h, review(), 200, `{"version":1,"instance":"`+instance+`","revision":3,"nowMs":121000,"current":{"name":"Breakfast","actor":"Tablet parent","startedMs":121000,"endsMs":180000}}`)
	check(t, h, post(start), 200, `{"version":1,"status":"replay","appliedRevision":1}`)
}

func TestStrictProtocol(t *testing.T) {
	h, _ := fixture(t)
	instance := getInstance(t, h)
	start := strings.Replace(start, "INSTANCE", instance, 1)
	for _, body := range []string{start + "{}", start + " trailing", "[]", strings.Repeat(" ", 5000) + start,
		strings.Replace(start, "bfc89806", "x", 1), strings.Replace(start, "deadlineMs", "DeadlineMs", 1),
		strings.Replace(start, "Brush teeth", "\xff", 1), strings.Replace(start, `"expected":0,`, "", 1),
		strings.Replace(start, `"expected":0`, `"expected":null`, 1), strings.Replace(start, `"expected":0`, `"expected":"0"`, 1),
		strings.Replace(start, `"version":1`, `"version":2`, 1), strings.Replace(start, `"start"`, `"force"`, 1),
		strings.Replace(start, "{", `{"actor":"Parent",`, 1), strings.Replace(start, "{", `{"expected":0,`, 1)} {
		check(t, h, post(body), 400, "")
	}
	r := post(start)
	r.Header.Set("Content-Type", "text/plain")
	check(t, h, r, 415, "")
	check(t, h, review(), 200, `{"version":1,"instance":"`+instance+`","revision":0,"nowMs":1000,"current":null}`)
}

func TestIndependentPermission(t *testing.T) {
	h, _ := fixture(t)
	instance := getInstance(t, h)
	for _, r := range []*http.Request{review(), post(start)} {
		r.Header.Set("Tailscale-User-Login", "preview@example.invalid")
		for _, a := range []string{"", "Bearer local-preview-only", auth + "X"} {
			r.Header.Set("Authorization", a)
			check(t, h, r, 401, "")
		}
		r.Header.Add("Authorization", auth)
		check(t, h, r, 401, "")
		r.Header.Set("Authorization", auth)
		r.Method = "PUT"
		check(t, h, r, 405, "")
	}
	check(t, h, review(), 200, `{"version":1,"instance":"`+instance+`","revision":0,"nowMs":1000,"current":null}`)
}
