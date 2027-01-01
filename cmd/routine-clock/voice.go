package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routine"
)

// Allow the worker 20 seconds plus local transport time per attempt.
const voiceAttempt = 22 * time.Second

func allowVoiceResponse(w http.ResponseWriter, budget time.Duration) {
	// Only authenticated voice requests need longer than the normal write deadline.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(budget + 3*time.Second))
}

func (s voiceSettings) model(provider string) string {
	return policy.VoiceModel(provider, s.CodexModel, s.ClaudeModel)
}
func (s voiceSettings) validModels() bool { return s.model("codex") != "" && s.model("claude") != "" }

type voiceSettings struct {
	CodexModel, ClaudeModel string
	Enabled                 bool
	Provider                string
	Fallback                bool
	Vacuum                  bool
	FullVacuum              bool
}
type voiceService struct {
	store              *routine.Store
	path, endpoint     string
	client             *http.Client
	mu                 sync.RWMutex
	settings           voiceSettings
	busy               chan struct{}
	pendingRobot       *pendingRobot
	names              robotNames
	refreshNames       time.Time
	historyMu          sync.Mutex
	historyWriteFailed bool
}
type interpretation struct {
	Tool    string          `json:"tool"`
	Args    json.RawMessage `json:"args"`
	Action  string          `json:"action"`
	Name    string          `json:"name"`
	Minutes int64           `json:"minutes"`
}

var providerFailure = errors.New("provider failed")
var unavailable = errors.New("voice worker unavailable")

func workerEndpoint() string {
	raw := os.Getenv("ROUTINE_VOICE_PORT")
	if raw == "" {
		raw = "8086"
	}
	port, err := strconv.ParseUint(raw, 10, 16)
	if err != nil || port < 1024 {
		return ""
	}
	return "http://127.0.0.1:" + strconv.FormatUint(port, 10)
}

func newVoice(store *routine.Store, path string) *voiceService {
	v := &voiceService{store: store, path: path + ".voice", endpoint: workerEndpoint(),
		client:   &http.Client{Transport: &http.Transport{Proxy: nil, MaxConnsPerHost: 3, IdleConnTimeout: 30 * time.Second}, Timeout: voiceAttempt, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		settings: voiceSettings{Provider: "claude", ClaudeModel: "sonnet-medium", Fallback: true}, busy: make(chan struct{}, 1)}
	var saved voiceSettings
	if data, err := os.ReadFile(v.path + ".json"); err == nil && json.Unmarshal(data, &saved) == nil && policy.VoiceProvider(saved.Provider) && saved.validModels() {
		v.settings = saved
	}
	return v
}
func (v *voiceService) current() voiceSettings {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.settings
}
func (v *voiceService) enabled() bool { return v.current().Enabled && v.token() != "" }
func (v *voiceService) token() string {
	if v.endpoint == "" {
		return ""
	}
	file := v.path + ".token"
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return ""
	}
	data, err := os.ReadFile(file)
	key := strings.TrimSpace(string(data))
	if err != nil || !tabletToken.MatchString(key) {
		return ""
	}
	return key
}
func (v *voiceService) save(settings voiceSettings) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := writeVoiceFile(v.path+".json", settings); err != nil {
		return err
	}
	v.pendingRobot = nil
	v.settings = settings
	return nil
}
func writeVoiceFile(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".voice-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closed := file.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	if err = os.Rename(file.Name(), path); err != nil {
		return err
	}
	return nil
}
func (v *voiceService) call(ctx context.Context, path string, body any, result any) error {
	token := v.token()
	if token == "" {
		return unavailable
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Content-Type", "application/json")
	client := v.client
	if data, ok := body.(map[string]string); ok && path == "/interpret" && data["vacuum"] == "on" {
		extended := *client
		extended.Timeout = 32 * time.Second
		client = &extended
	}
	res, err := client.Do(r)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusGatewayTimeout:
		return context.DeadlineExceeded
	case http.StatusBadGateway:
		return providerFailure
	}
	if res.StatusCode != 200 {
		return unavailable
	}
	reply, err := io.ReadAll(io.LimitReader(res.Body, 8193))
	if err != nil || len(reply) > 8192 || json.Unmarshal(reply, result) != nil {
		return unavailable
	}
	return nil
}
func (v *voiceService) interpret(ctx context.Context, provider string, entry *voiceEntry, activity string) (interpretation, error) {
	start := time.Now()
	var out interpretation
	data := map[string]string{"provider": provider, "text": entry.Transcript, "activity": activity}
	settings := v.current()
	data["model"] = settings.model(provider)
	if settings.Vacuum && settings.FullVacuum && (entry.robot != nil || policy.RobotMention(entry.Transcript)) {
		data["vacuum"] = "on"
		if entry.robot != nil && entry.robot.vocabulary != "" {
			data["vocabulary"] = entry.robot.vocabulary
		}
	}
	err := v.call(ctx, "/interpret", data, &out)
	entry.attempt(provider, data["model"], start, err)
	return out, err
}
func (v *voiceService) resolve(ctx context.Context, s voiceSettings, entry *voiceEntry, activity string) (interpretation, error) {
	if entry.robot != nil && entry.robot.shortcut != "" {
		return shortcutStart(entry.robot.shortcut), nil
	}
	if s.FullVacuum && s.Vacuum && policy.RobotBattery(entry.permissionText()) {
		return interpretation{Action: "vacuum", Tool: "vacuum_status", Args: json.RawMessage("{}")}, nil
	}
	// Leave time for the robot before the tablet stops listening.
	if s.FullVacuum && s.Vacuum && policy.RobotMention(entry.permissionText()) {
		bounded, cancel := context.WithTimeout(ctx, 40*time.Second)
		defer cancel()
		ctx = bounded
	}
	out, err := v.interpret(ctx, s.Provider, entry, activity)
	next := policy.VoiceFallback(s.Provider, s.Fallback, err != nil)
	if next != "" && ctx.Err() == nil && v.current() == s {
		return v.interpret(ctx, next, entry, activity)
	}
	return out, err
}

func (v *voiceService) warm(ctx context.Context, provider string) bool {
	var state loginResponse
	return v.call(ctx, "/warm", map[string]string{"provider": provider, "model": v.current().model(provider)}, &state) == nil && state.State == "connected"
}
