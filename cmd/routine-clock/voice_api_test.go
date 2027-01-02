package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestVoiceAPIKey(t *testing.T) {
	const key = "sk-ant-" + "fake-for-test-only-01234567890123456789"
	path := filepath.Join(t.TempDir(), "clock")
	deviceConfig(t, path+".voice.token", strings.Repeat("A", 40))
	var mu sync.Mutex
	saved := false
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var req map[string]string
		if json.NewDecoder(r.Body).Decode(&req) != nil || req["provider"] != "claude" {
			t.Error("wrong request")
			w.WriteHeader(400)
			return
		}
		if r.URL.Path != "/key/save" && req["key"] != "" {
			t.Error("key escaped")
		}
		switch r.URL.Path {
		case "/key/save":
			if req["key"] != key || len(req) != 2 {
				t.Error("wrong save")
			}
			saved = true
		case "/key/remove":
			saved = false
		case "/key/status":
		case "/warm", "/interpret":
			if !saved || req["model"] != "api-sonnet-medium" {
				t.Error("wrong model or missing key")
			}
			if r.URL.Path == "/interpret" {
				fmt.Fprint(w, `{"action":"start","name":"TV time","minutes":20}`)
				return
			}
		default:
			t.Error("unrecognized request", r.URL.Path)
		}
		state := "disconnected"
		if saved {
			state = "connected"
		}
		fmt.Fprintf(w, `{"state":%q,"code":%q}`, state, key)
	}))
	defer worker.Close()
	v := newVoice(nil, path)
	v.endpoint = worker.URL
	check := func(body string, status int, expected string) {
		t.Helper()
		w := voicePage(v, body, "https://clock.example", "parent")
		if w.Code != status || !strings.Contains(w.Body.String(), expected) || strings.Contains(w.Body.String(), key) {
			t.Errorf("unexpected voice response %d, expected %d and %q with no key", w.Code, status, expected)
		}
	}
	check("", 200, `name="apiKey"`)
	check("", 200, `value="api-haiku"`)
	const save = "action=save&provider=claude&enabled=on&fallback=on&claudeModel=api-sonnet-medium"
	check(save, 400, "Save a Claude API key")
	check("action=save&enabled=on&provider=codex&fallback=on&claudeModel=api-haiku", 400, "Save a Claude API key")
	check("action=save&enabled=on&provider=codex&codexModel=api-haiku", 400, "")
	check("action=save&provider=claude&claudeModel=api-haiku", 200, "Settings saved.")
	check("action=keySave&provider=codex&apiKey="+key, 400, "")
	check("action=keySave&provider=claude&apiKey=bad", 400, "")
	check("action=keySave&provider=claude&apiKey="+key, 200, "API key saved")
	check("action=keyStatus&provider=claude", 200, "API key is stored")
	check(save, 200, `value="api-sonnet-medium" selected`)
	check("action=test&provider=claude", 200, "No timer started")
	check("action=keyRemove&provider=claude", 400, "")
	check("action=keyRemove&provider=claude&confirm=on", 200, "API key removed")
	check("action=keyStatus&provider=claude", 200, "No Claude API key")
	for _, file := range mustFiles(t, filepath.Dir(path)) {
		data, err := os.ReadFile(file)
		if err != nil || strings.Contains(string(data), key) {
			t.Fatal("secret storage check failed")
		}
	}
}

func mustFiles(t *testing.T, dir string) []string {
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil || len(files) == 0 {
		t.Fatal("missing settings")
	}
	return files
}

func TestVoiceAPIParentGate(t *testing.T) {
	deviceConfig(t, setupDevices(t), testTablet("test").line())
	h, _ := startPrivate(t)
	const body = "action=keySave&provider=claude&apiKey=invalid"
	if voicePage(h, body, "https://other.example", "test@example.invalid").Code != 403 || voicePage(h, body, "https://clock.example", "other@example.invalid").Code != 403 {
		t.Fatal("key form exposed")
	}
}
