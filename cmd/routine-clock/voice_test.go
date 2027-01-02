package main

import (
	"encoding/json"
	"fmt"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func voicePage(h http.Handler, body, origin, actor string) *httptest.ResponseRecorder {
	method := "POST"
	if body == "" {
		method = "GET"
	}
	r := httptest.NewRequest(method, "https://clock.example/voice", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Tailscale-User-Login", actor)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestVoiceParentGate(t *testing.T) {
	file := setupDevices(t)
	device := testTablet("test")
	deviceConfig(t, file, device.line())
	h, _ := startPrivate(t)
	const parent = "test@example.invalid"
	if w := voicePage(h, "", "", parent); w.Code != 200 || !strings.Contains(w.Body.String(), "Voice controls") {
		t.Fatalf("missing private voice page: %d %s", w.Code, w.Body)
	}
	if voicePage(h, "", "", parent).Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal("browser must preserve Origin on same-site sign-in form POST")
	}
	if voicePage(h, "", "", "other@example.invalid").Code != 403 || voicePage(h, "action=login&provider=codex", "https://other.example", parent).Code != 403 {
		t.Fatal("login exposed")
	}
	tabletResponse(t, h, "/voice", device.write, "", 403)
	tabletResponse(t, h, "/v1/voice", device.read, "{}", 401)
	tabletResponse(t, h, "/v1/voice", device.write, "{}", 403)
	if w := voicePage(h, "action=save&provider=codex&enabled=on", "https://clock.example", parent); w.Code != 503 {
		t.Fatal("voice without worker", w.Code)
	}
	if sendTablet(h, "/v1/offline", "", "Bearer "+device.read).Header().Get("X-Clock-Voice") != "" {
		t.Fatal("voice advertised without setup")
	}
}

func TestVoiceClock(t *testing.T) {
	file := setupDevices(t)
	k := testTablet("voice")
	deviceConfig(t, file, k.line())
	path := os.Getenv("ROUTINE_DB")
	store, err := routine.Open(path, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	token := strings.Repeat("A", 40)
	deviceConfig(t, path+".voice.token", token)
	v := newVoice(store, path)
	var calls []string
	warmed := make(chan bool, 3)
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("bad worker authentication")
			http.Error(w, "", 401)
			return
		}
		var req map[string]string
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("bad body")
			return
		}
		switch r.URL.Path {
		case "/login/start":
			if req["actor"] != "test@example.invalid" {
				t.Error("missing parent scope")
			}
			url := "https://auth.openai.com/codex/device"
			if req["provider"] == "claude" {
				url = "https://evil.example/oauth/authorize"
			}
			fmt.Fprintf(w, `{"state":"pending","url":%q,"code":"CODE-123"}`, url)
		case "/warm":
			warmed <- true
			fmt.Fprint(w, `{"state":"connected"}`)
		case "/login/finish", "/login/status":
			fmt.Fprint(w, `{"state":"connected"}`)
		case "/interpret":
			calls = append(calls, req["provider"])
			if req["provider"] == "codex" {
				http.Error(w, "worker failed", 504)
				return
			}
			switch req["text"] {
			case "five more":
				fmt.Fprint(w, `{"action":"extend","name":"TV time","minutes":5}`)
			case "stop":
				fmt.Fprint(w, `{"action":"cancel","name":"TV time","minutes":0}`)
			case "how long":
				fmt.Fprint(w, `{"action":"query","name":"","minutes":0}`)
			case "change settings":
				fmt.Fprint(w, `{"action":"replace","name":"Shower","minutes":20}`)
			default:
				fmt.Fprint(w, `{"action":"start","name":"TV time","minutes":20}`)
			}
		default:
			t.Error("unexpected request", r.URL.Path)
		}
	}))
	defer worker.Close()
	v.endpoint = worker.URL
	const origin = "https://clock.example"
	const parent = "test@example.invalid"
	h, err := parentRoutes(store, origin, []string{parent}, "", nil, nil, v)
	if err != nil {
		t.Fatal(err)
	}
	h, err = withTablets(store, h, "", file, nil, v)
	if err != nil {
		t.Fatal(err)
	}
	post := func(form string) string {
		w := voicePage(h, form, origin, parent)
		if w.Code != 200 {
			t.Fatalf("%s %d %s", form, w.Code, w.Body)
		}
		return w.Body.String()
	}
	if !strings.Contains(post("action=login&provider=codex"), "CODE-123") {
		t.Fatal("no device code")
	}
	if strings.Contains(post("action=login&provider=claude"), "evil.example") {
		t.Fatal("untrusted link")
	}
	if !strings.Contains(post("action=finish&provider=claude&code=sample"), "Connected") {
		t.Fatal("login not completed")
	}
	if strings.Contains(post(""), "CODE-123") {
		t.Fatal("code persisted")
	}
	post("action=save&provider=codex&enabled=on&fallback=on")
	select {
	case <-warmed:
	case <-time.After(time.Second):
		t.Fatal("no warmup on save")
	}
	post("action=status&provider=codex")
	select {
	case <-warmed:
	case <-time.After(time.Second):
		t.Fatal("Codex cold after sign-in")
	}
	if !newVoice(store, path).enabled() {
		t.Fatal("settings lost")
	}
	week := sendTablet(h, "/v1/offline", "", "Bearer "+k.read)
	if week.Header().Get("X-Clock-Voice") != "enabled" {
		t.Fatal("no opt in")
	}
	var state struct{ Instance string }
	json.Unmarshal(week.Body.Bytes(), &state)
	send := func(text string, rev int, want int) string {
		body := fmt.Sprintf(`{"instance":%q,"commandId":"ac963548-e3e5-4a8c-a419-d2801535fb%02d","expectedRevision":%d,"text":%q}`, state.Instance, rev, rev, text)
		return tabletResponse(t, h, "/v1/voice", k.write, body, want)
	}
	if !strings.Contains(send("telly", 0, 200), "20") || strings.Join(calls, ",") != "codex,claude" {
		t.Fatalf("fallback %v", calls)
	}
	send("telly", 0, 409)
	if len(calls) != 2 {
		t.Fatal("replayed provider")
	}
	if !strings.Contains(send("five more", 1, 200), "5") {
		t.Fatal("extend")
	}
	if !strings.Contains(send("how long", 2, 200), "25") {
		t.Fatal("query")
	}
	send("change settings", 2, 200)
	send("stop", 2, 200)
	after, err := store.Snapshot(t.Context())
	if err != nil || after.Revision != 3 || after.Current != nil {
		t.Fatal(after, err)
	}
	post("action=save&provider=codex&enabled=on")
	send("<script>private</script>", 3, 503)
	post("action=save&provider=codex")
	send("telly", 3, 403)
	post("action=test&provider=claude")
	log := voicePage(newVoice(store, path), "", origin, parent).Body.String()
	if strings.Contains(log, "<script>private</script>") {
		t.Fatal("unsafe transcript")
	}
	for _, want := range []string{"&lt;script&gt;private&lt;/script&gt;", "five more", "Recent requests", "Hong Kong", "Codex · Timed out", "Claude · Responded", "Clock changed", "Voice disabled", "Start · Applied", "Stop · Applied", "Parent test", "Clarification needed"} {
		if !strings.Contains(log, want) {
			t.Errorf("missing %q", want)
		}
	}
	history := path + ".voice.history"
	raw, err := os.ReadFile(history)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(history)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("history must be private")
	}
	for _, secret := range []string{`"TV time"`, "CODE-123", token, "worker failed", "test@example.invalid", "sample", "ac963548"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("logged %s", secret)
		}
	}
	for i := 0; i < 32; i++ {
		send("telly", 3, 403)
	}
	if got := strings.Count(post(""), "data-voice-entry"); got != 30 {
		t.Fatalf("expected last 30 only, got %d", got)
	}
	if strings.Contains(post(""), "five more") {
		t.Fatal("old transcript retained")
	}
	if err := os.Remove(history); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(history, 0700); err != nil {
		t.Fatal(err)
	}
	post("action=save&provider=claude&enabled=on")
	send("telly", 3, 200)
	if !strings.Contains(post(""), "History unavailable") {
		t.Fatal("missing storage warning")
	}
}
func TestVoiceWorkerPort(t *testing.T) {
	for _, tc := range []struct{ value, want string }{{"", "http://127.0.0.1:8086"}, {"28555", "http://127.0.0.1:28555"}, {"invalid", ""}, {"8086@example.com", ""}, {"80", ""}, {"65536", ""}} {
		t.Setenv("ROUTINE_VOICE_PORT", tc.value)
		if v := newVoice(nil, "test"); v.endpoint != tc.want {
			t.Fatalf("worker %q: %q", tc.value, v.endpoint)
		}
	}
}

func TestVoiceRevocation(t *testing.T) {
	path := t.TempDir() + "/clock"
	deviceConfig(t, path+".voice.token", strings.Repeat("A", 40))
	v := newVoice(nil, path)
	s := voiceSettings{Enabled: true, Provider: "codex", Fallback: true}
	if err := v.save(s); err != nil {
		t.Fatal(err)
	}
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !v.current().Fallback {
			t.Error("sent transcript after revocation")
		}
		if err := v.save(voiceSettings{Provider: "codex"}); err != nil {
			t.Error(err)
		}
		w.WriteHeader(503)
	}))
	defer worker.Close()
	v.endpoint = worker.URL
	v.resolve(t.Context(), s, &voiceEntry{Transcript: "stop"}, "")
	if err := os.Chmod(path+".voice.token", 0644); err != nil {
		t.Fatal(err)
	}
	if v.token() != "" {
		t.Error("accepted public token")
	}
}

func TestVoiceRestart(t *testing.T) {
	file := setupDevices(t)
	deviceConfig(t, file, testTablet("test").line())
	path := os.Getenv("ROUTINE_DB")
	deviceConfig(t, path+".voice.token", strings.Repeat("A", 40))
	if err := newVoice(nil, path).save(voiceSettings{Enabled: true, Provider: "codex"}); err != nil {
		t.Fatal(err)
	}
	warm := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		warm <- r.URL.Path
		fmt.Fprint(w, `{"state":"connected"}`)
	}))
	defer server.Close()
	t.Setenv("ROUTINE_VOICE_PORT", strings.TrimPrefix(server.URL, "http://127.0.0.1:"))
	startPrivate(t)
	select {
	case path := <-warm:
		if path != "/warm" {
			t.Fatal(path)
		}
	case <-time.After(time.Second):
		t.Fatal("no warmup on restart")
	}
}

type deadlineTransport struct{ t *testing.T }

func (d deadlineTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	end, ok := r.Context().Deadline()
	if !ok || time.Until(end) < 21*time.Second || time.Until(end) > 22*time.Second {
		d.t.Errorf("voice attempt has %v left", time.Until(end))
	}
	return nil, unavailable
}

type voiceWriter struct {
	*httptest.ResponseRecorder
	deadline time.Time
}

func (w *voiceWriter) SetWriteDeadline(end time.Time) error { w.deadline = end; return nil }

func TestVoiceSlowProvider(t *testing.T) {
	path := t.TempDir() + "/clock"
	store, err := routine.Open(path, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	deviceConfig(t, path+".voice.token", strings.Repeat("A", 40))
	v := newVoice(store, path)
	v.settings = voiceSettings{Enabled: true, Provider: "codex", Fallback: true}
	v.client.Transport = deadlineTransport{t}
	check := func(handler http.Handler, body, media string, minimum time.Duration) {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", media)
		w := &voiceWriter{ResponseRecorder: httptest.NewRecorder()}
		handler.ServeHTTP(w, r)
		if w.Code != 503 {
			t.Fatal(w.Code, w.Body)
		}
		if time.Until(w.deadline) < minimum {
			t.Errorf("write deadline too early for %s", media)
		}
	}
	check(v, "action=test&provider=codex", "application/x-www-form-urlencoded", 22*time.Second)
	check(v.tablet("home", "test"), `{"instance":"home","commandId":"ac963548-e3e5-4a8c-a419-d2801535fb01","expectedRevision":0,"text":"stop"}`, "application/json", 44*time.Second)
}

func TestVoiceUntimedStories(t *testing.T) {
	state := routine.State{Current: &routine.Activity{Plan: routine.Plan{Name: "Stories", Untimed: true}, Ends: 300000}}
	if got := spokenTime(state); got != "Stories has no timer." {
		t.Fatal(got)
	}
}
