package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestVoiceModelChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock")
	deviceConfig(t, path+".voice.token", strings.Repeat("A", 40))
	deviceConfig(t, path+".voice.json", `{"Enabled":true,"Provider":"codex","Fallback":true}`)
	calls := make(chan string, 10)
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]string
		json.NewDecoder(r.Body).Decode(&req)
		calls <- r.URL.Path + " " + req["provider"] + " " + req["model"]
		if r.URL.Path == "/warm" {
			fmt.Fprint(w, `{"state":"connected"}`)
			return
		}
		if req["provider"] == "codex" {
			w.WriteHeader(502)
			return
		}
		fmt.Fprint(w, `{"action":"start","name":"TV time","minutes":20}`)
	}))
	defer worker.Close()
	v := newVoice(nil, path)
	v.endpoint = worker.URL
	page := func(body string) *httptest.ResponseRecorder {
		return voicePage(v, body, "https://clock.example", "parent")
	}
	for _, option := range []string{`value="gpt-6-luna" selected`, `value="haiku" selected`, "gpt-6-sol", "gpt-6-astra", "gpt-6.1-sol", "gpt-6.1-terra", "sonnet", "sonnet-medium", "opus"} {
		if !strings.Contains(page("").Body.String(), option) {
			t.Error("missing", option)
		}
	}
	const save = "action=save&provider=codex&fallback=on&enabled=on"
	for _, bad := range []string{"codexModel=sonnet", "claudeModel=--help", "codexModel=unknown"} {
		if page(save+"&"+bad).Code != 400 {
			t.Fatal("invalid model saved", bad)
		}
	}
	if page(save+"&codexModel=gpt-6.1-sol&claudeModel=opus").Code != 200 {
		t.Fatal("save failed")
	}
	if got := <-calls; got != "/warm codex gpt-6.1-sol" {
		t.Fatal(got)
	}
	v = newVoice(nil, path)
	v.endpoint = worker.URL
	if !strings.Contains(page("").Body.String(), `value="opus" selected`) {
		t.Fatal("lost selection")
	}
	entry := &voiceEntry{Transcript: "TV time please"}
	if _, err := v.resolve(t.Context(), v.current(), entry, ""); err != nil {
		t.Fatal(err)
	}
	if <-calls != "/interpret codex gpt-6.1-sol" || <-calls != "/interpret claude opus" {
		t.Fatal("fallback model lost")
	}
	if !strings.Contains(entry.Attempts[0], "gpt-6.1-sol") || !strings.Contains(entry.Attempts[1], "opus") {
		t.Fatal(entry.Attempts)
	}
	if page("action=test&provider=claude").Code != 200 || <-calls != "/interpret claude opus" {
		t.Fatal("wrong test model")
	}
}

func TestVoiceModelNewInstall(t *testing.T) {
	v := newVoice(nil, filepath.Join(t.TempDir(), "clock"))
	s := v.current()
	if s.Provider != "claude" || s.model("claude") != "sonnet-medium" || !s.Fallback || s.model("codex") != "gpt-6-luna" || s.Enabled {
		t.Fatal(s)
	}
}
