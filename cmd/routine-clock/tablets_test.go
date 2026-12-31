package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type tabletKeys struct{ device, read, write string }

func testTablet(name string) tabletKeys {
	return tabletKeys{name, rand.Text() + rand.Text(), rand.Text() + rand.Text()}
}
func (k tabletKeys) line() string { return k.device + " " + k.read + " " + k.write + "\n" }
func setupDevices(t *testing.T) string {
	dir := t.TempDir()
	file := filepath.Join(dir, "tablets")
	t.Setenv("ROUTINE_TABLETS_FILE", file)
	t.Setenv("ROUTINE_DB", filepath.Join(dir, "routine.sqlite"))
	t.Setenv("ROUTINE_ORIGIN", "https://clock.example")
	t.Setenv("ROUTINE_PARENTS", "test@example.invalid")
	t.Setenv("ROUTINE_DISPLAY_TOKEN", "")
	return file
}
func deviceConfig(t *testing.T, file, content string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}
func startPrivate(t *testing.T) (http.Handler, func()) {
	t.Helper()
	h, stop, err := configure(false, demoHost)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return h, stop
}
func tabletResponse(t *testing.T, h http.Handler, path, token, body string, want int) string {
	t.Helper()
	w := sendTablet(h, path, body, "Bearer "+token)
	if w.Code != want {
		t.Fatalf("%s got %d want %d", path, w.Code, want)
	}
	return w.Body.String()
}
func TestPrivateTabletRoundTrip(t *testing.T) {
	file := setupDevices(t)
	a, b := testTablet("one"), testTablet("two")
	deviceConfig(t, file, a.line()+b.line())
	h, stop := startPrivate(t)
	var week struct{ Instance string }
	data := tabletResponse(t, h, "/v1/offline", a.read, "", 200)
	if json.Unmarshal([]byte(data), &week) != nil || len(week.Instance) < 26 {
		t.Fatal("missing sync identity")
	}
	ids := map[string]string{}
	for _, k := range []tabletKeys{a, b} {
		tabletResponse(t, h, "/v1/display", k.read, "", 200)
		tabletResponse(t, h, "/v1/offline", k.write, "", 401)
		tabletResponse(t, h, "/v1/review", k.read, "", 401)
		tabletResponse(t, h, "/v1/commands", k.read, "{}", 401)
		tabletResponse(t, h, "/", k.write, "", 403)
		review := tabletResponse(t, h, "/v1/review", k.write, "", 200)
		var result struct{ Instance string }
		if json.Unmarshal([]byte(review), &result) != nil || result.Instance == "" {
			t.Fatal("missing tablet identity")
		}
		ids[k.write] = result.Instance
		if !strings.Contains(tabletResponse(t, h, "/v1/offline", k.read, "", 200), result.Instance) {
			t.Fatal("inconsistent instance")
		}
	}
	if ids[a.write] == ids[b.write] {
		t.Fatal("mismatched read and write keys can pass pairing")
	}
	tabletResponse(t, h, "/v1/review", "local-command-preview-only", "", 401)
	tabletResponse(t, h, "/v1/offline", "local-preview-only", "", 401)
	body := fmt.Sprintf(`{"version":1,"instance":"%s","id":"ac963548-e3e5-4a8c-a419-d2801535fb0a","expected":0,"choice":"start","name":"Cereal","deadlineMs":%d}`, week.Instance, time.Now().Add(10*time.Minute).UnixMilli())
	submit := func(key, want string) {
		t.Helper()
		reply := tabletResponse(t, h, "/v1/commands", key, strings.Replace(body, week.Instance, ids[key], 1), 200)
		if !strings.Contains(reply, `"status":"`+want+`"`) {
			t.Fatal(reply)
		}
	}
	submit(a.write, "applied")
	submit(b.write, "stale")
	state := tabletResponse(t, h, "/v1/offline", b.read, "", 200)
	if !strings.Contains(state, "Cereal") || strings.Contains(state, "actor") {
		t.Fatal("wrong child snapshot")
	}
	stop()
	deviceConfig(t, file, a.line())
	h, _ = startPrivate(t)
	submit(a.write, "replay")
	tabletResponse(t, h, "/v1/review", b.write, "", 401)
	tabletResponse(t, h, "/v1/offline", b.read, "", 401)
}

func TestPrivateTabletConfiguration(t *testing.T) {
	file := setupDevices(t)
	a, b := testTablet("a"), testTablet("b")
	for name, content := range map[string]string{
		"missing file": "", "repeated device": a.line() + a.line(), "short": "a short token\n", "shared key": a.line() + strings.Replace(b.line(), b.write, a.read, 1), "invalid name": strings.Replace(a.line(), "a ", "bad! ", 1), "trailing field": strings.TrimSpace(a.line()) + " extra\n",
	} {
		t.Run(name, func(t *testing.T) {
			if content != "" {
				deviceConfig(t, file, content)
			}
			_, stop, err := configure(false, demoHost)
			if err == nil {
				stop()
				t.Error("unsafe config accepted")
			} else if strings.Contains(err.Error(), a.read) {
				t.Error("leaked key")
			}
		})
	}
	deviceConfig(t, file, a.line())
	t.Setenv("ROUTINE_DISPLAY_TOKEN", a.write)
	if _, stop, err := configure(false, demoHost); err == nil {
		stop()
		t.Error("legacy credential collision accepted")
	}
}

func TestPrivateTabletHeaders(t *testing.T) {
	file := setupDevices(t)
	a := testTablet("a")
	deviceConfig(t, file, a.line())
	h, _ := startPrivate(t)
	for _, header := range []string{"Origin", "Tailscale-Funnel-Request", "Authorization"} {
		r := httptest.NewRequest("GET", "/v1/offline", nil)
		r.Header.Set("Authorization", "Bearer "+a.read)
		r.Header.Add(header, "untrusted")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 && w.Code != 403 {
			t.Fatal(header, w.Code)
		}
	}
}
