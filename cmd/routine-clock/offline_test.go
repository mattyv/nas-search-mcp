package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
)

func TestOfflineMatchesDemoSession(t *testing.T) {
	instance := func() string {
		t.Helper()
		h, close, err := demoHandler(demoHost)
		if err != nil {
			t.Fatal(err)
		}
		defer close()
		get := func(path, credential string) string {
			t.Helper()
			w := sendTablet(h, path, "", credential)
			var state struct{ Instance string }
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || len(state.Instance) < 26 {
				t.Fatalf("missing instance at %s: %d", path, w.Code)
			}
			return state.Instance
		}
		expected := get("/v1/review", previewBearer)
		for range 2 {
			if got := get("/v1/offline", "Bearer local-preview-only"); got != expected {
				t.Fatal("display and command sessions differ")
			}
		}
		if w := sendTablet(h, "/v1/offline", "", previewBearer); w.Code != http.StatusUnauthorized {
			t.Fatal("wrong bearer", w.Code)
		}
		if w := sendTablet(h, "/v1/offline", "{}", "Bearer local-preview-only"); w.Code != http.StatusMethodNotAllowed {
			t.Fatal("POST accepted", w.Code)
		}
		return expected
	}
	if instance() == instance() {
		t.Fatal("reused session across previews")
	}
}

func TestOfflineDisabledOutsideDemo(t *testing.T) {
	const tok = "12345678901234567890123456789012"
	t.Setenv("ROUTINE_DB", filepath.Join(t.TempDir(), "clock.db"))
	t.Setenv("ROUTINE_DISPLAY_TOKEN", tok)
	t.Setenv("ROUTINE_ORIGIN", "https://clock.example")
	t.Setenv("ROUTINE_PARENTS", "parent@example.com")
	h, close, err := configure(false, demoHost)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	if w := sendTablet(h, "/v1/offline", "", "Bearer "+tok); w.Code != 403 {
		t.Fatalf("offline enabled outside demo: %d", w.Code)
	}
}
