package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func displayRequest(h http.Handler, host, token string) int {
	r := httptest.NewRequest("GET", "http://"+host+"/v1/display", nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}
func TestProductionDisplayConfig(t *testing.T) {
	t.Setenv("ROUTINE_DB", filepath.Join(t.TempDir(), "clock.db"))
	t.Setenv("ROUTINE_ORIGIN", "https://clock.example")
	t.Setenv("ROUTINE_PARENTS", "parent@example.net")
	const host = "clock.example"
	const token = "0123456789abcdef0123456789abcdef"
	for _, configured := range []string{"", token} {
		t.Setenv("ROUTINE_DISPLAY_TOKEN", configured)
		h, close, err := configure(false, host)
		if err != nil {
			t.Fatal(err)
		}
		if configured == "" {
			if got := displayRequest(h, host, token); got != 404 {
				t.Errorf("disabled display returned %d", got)
			}
		} else {
			if displayRequest(h, host, token) != 200 || displayRequest(h, host, "local-preview-only") != 401 {
				t.Error("wrong production token")
			}
			rejectParentWrite(t, h, "https://"+host, token)
		}
		close()
	}
	short := token[:31]
	t.Setenv("ROUTINE_DISPLAY_TOKEN", short)
	_, close, err := configure(false, host)
	if err == nil {
		close()
		t.Fatal("short token accepted")
	}
	if strings.Contains(err.Error(), short) {
		t.Fatal("token in error")
	}
}
func TestDisposableDisplay(t *testing.T) {
	const host = "127.0.0.1:18085"
	const token = "local-preview-only"
	production := strings.Repeat("z", 32)
	t.Setenv("ROUTINE_DISPLAY_TOKEN", production)
	h, close, err := configure(true, host)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	if displayRequest(h, host, token) != 200 || displayRequest(h, host, production) != 401 || displayRequest(h, host, "") != 401 || displayRequest(h, "attacker.example", token) != 403 {
		t.Fatal("wrong preview authentication")
	}
	rejectParentWrite(t, h, "http://"+host, token)
}
func rejectParentWrite(t *testing.T, h http.Handler, origin, token string) {
	t.Helper()
	r := httptest.NewRequest("POST", origin+"/", strings.NewReader("id=AAAAAAAAAAAAAAAAAAAAAAAAAA&name=Reading&minutes=15&choice=start&revision=0"))
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Origin", origin)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("parent POST with display credential returned %d", w.Code)
	}
}
