package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const demoHost = "127.0.0.1:18085"
const previewBearer = "Bearer local-command-preview-only"

func sendTablet(h http.Handler, path, body, token string) *httptest.ResponseRecorder {
	method := "GET"
	if body != "" {
		method = "POST"
	}
	r := httptest.NewRequest(method, "http://"+demoHost+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestTabletPreviewOnly(t *testing.T) {
	t.Setenv("ROUTINE_DB", filepath.Join(t.TempDir(), "clock.db"))
	t.Setenv("ROUTINE_ORIGIN", "https://clock.example")
	t.Setenv("ROUTINE_PARENTS", "parent@example.com")
	h, close, err := configure(false, demoHost)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	for path, body := range map[string]string{"/v1/review": "", "/v1/commands": "{}"} {
		if w := sendTablet(h, path, body, previewBearer); w.Code != http.StatusForbidden {
			t.Errorf("production %s got %d", path, w.Code)
		}
	}
}
func TestStaleTabletAfterBrowserEdit(t *testing.T) {
	h, close, err := demoHandler(demoHost)
	if err != nil {
		t.Fatal(err)
	}
	defer close()
	for path, body := range map[string]string{"/v1/review": "", "/v1/commands": "{}"} {
		if w := sendTablet(h, path, body, "Bearer local-preview-only"); w.Code != 401 {
			t.Fatalf("display credential %s got %d", path, w.Code)
		}
	}
	rejectParentWrite(t, h, "http://"+demoHost, "local-command-preview-only")
	first := sendTablet(h, "/v1/review", "", previewBearer)
	var review struct{ Instance string }
	if json.Unmarshal(first.Body.Bytes(), &review) != nil || review.Instance == "" {
		t.Fatal("missing instance")
	}
	deadline := time.Now().Add(10 * time.Minute).UnixMilli()
	body := fmt.Sprintf(`{"version":1,"instance":"%s","id":"ac963548-e3e5-4a8c-a419-d2801535fb0a","expected":0,"choice":"start","name":"Brush teeth","deadlineMs":%d}`, review.Instance, deadline)
	sendTablet(h, "/v1/commands", body, previewBearer) // The first response is lost.
	retry := sendTablet(h, "/v1/commands", body, previewBearer)
	if retry.Code != 200 || strings.TrimSpace(retry.Body.String()) != `{"version":1,"status":"replay","appliedRevision":1}` {
		t.Fatal(retry.Code, retry.Body)
	}
	r := httptest.NewRequest("POST", "http://"+demoHost+"/", strings.NewReader("id=AAAAAAAAAAAAAAAAAAAAAAAAAA&revision=1&choice=replace&name=Breakfast&minutes=15"))
	r.Header.Set("Origin", "http://"+demoHost)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 303 {
		t.Fatal("browser replace", w.Code)
	}
	replace := strings.NewReplacer("ac963548", "bc963548", `"expected":0`, `"expected":1`, "start", "replace").Replace(body)
	stale := sendTablet(h, "/v1/commands", replace, previewBearer)
	if stale.Code != 200 || strings.TrimSpace(stale.Body.String()) != `{"version":1,"status":"stale","appliedRevision":0}` {
		t.Fatal(stale.Code, stale.Body)
	}
	current := sendTablet(h, "/v1/review", "", previewBearer)
	if current.Code != 200 || !strings.Contains(current.Body.String(), `"name":"Breakfast","actor":"preview@example.invalid"`) {
		t.Fatal(current.Code, current.Body)
	}
}
