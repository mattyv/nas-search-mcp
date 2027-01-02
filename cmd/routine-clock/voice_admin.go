package main

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

//go:embed voice.html
var voiceHTML string
var voiceTemplate = template.Must(template.New("voice").Parse(voiceHTML))

type loginResponse struct{ State, URL, Code string }
type voiceView struct {
	History voiceHistory
	voiceSettings
	Ready                                    bool
	Message, LoginProvider, Link, DeviceCode string
}

func (v *voiceService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Inherit same-origin so browser form posts retain Origin. External sign-in links use noreferrer.
	w.Header().Set("Cache-Control", "no-store")
	view := voiceView{Ready: v.token() != ""}
	status := http.StatusOK
	if r.Method == http.MethodPost {
		allowVoiceResponse(w, voiceAttempt)
		status = v.adminAction(w, r, &view)
	}
	view.voiceSettings = v.current()
	view.CodexModel = view.model("codex")
	view.ClaudeModel = view.model("claude")
	view.History = v.history()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	voiceTemplate.Execute(w, view)
}

func (v *voiceService) adminAction(w http.ResponseWriter, r *http.Request, page *voiceView) int {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/x-www-form-urlencoded" || r.ParseForm() != nil {
		return 400
	}
	for _, values := range r.PostForm {
		if len(values) != 1 {
			return 400
		}
	}
	provider := r.PostForm.Get("provider")
	if !policy.VoiceProvider(provider) {
		return 400
	}
	action := r.PostForm.Get("action")
	if action == "save" {
		s := voiceSettings{Enabled: r.PostForm.Get("enabled") == "on", Provider: provider, Vacuum: r.PostForm.Get("vacuum") == "on", FullVacuum: r.PostForm.Get("vacuum") == "on" && r.PostForm.Get("fullVacuum") == "on", Fallback: r.PostForm.Get("fallback") == "on"}
		s.CodexModel = r.PostForm.Get("codexModel")
		s.ClaudeModel = r.PostForm.Get("claudeModel")
		if !s.validModels() {
			return 400
		}
		if s.Enabled && !page.Ready {
			return 503
		}
		if policy.VoiceNeedsKey(s.Enabled, s.Provider, s.Fallback, s.ClaudeModel) {
			if status := v.requireClaudeKey(r.Context(), page); status != http.StatusOK {
				return status
			}
		}
		if err := v.save(s); err != nil {
			page.Message = "Settings could not be saved."
			return 503
		}
		page.Message = "Settings saved."
		if s.Enabled {
			if !v.warm(r.Context(), provider) {
				page.Message += " Check the selected provider’s connection before using voice."
			}
		}
		return 200
	}
	if !page.Ready {
		return 503
	}
	if strings.HasPrefix(action, "key") {
		return v.keyAction(r, page, action, provider)
	}
	if action == "test" {
		start := time.Now()
		entry := &voiceEntry{Started: start, Source: "Parent test", Transcript: "Set a TV timer for twenty minutes.", Outcome: "Test failed"}
		defer v.record(r.Context(), entry)
		reply, err := v.interpret(r.Context(), provider, entry, "")
		if err != nil {
			page.Message = "No response. Check the provider sign-in."
			if policy.VoiceUsesAPI(v.current().model(provider)) {
				page.Message = "The API test failed. Check the key, account credits and recent requests."
			}
			return 503
		}
		if reply.Action != "start" || reply.Minutes != 20 || reply.Name != "TV time" {
			entry.Outcome = "Unexpected answer"
			page.Message = "The provider answered but misunderstood the TV timer test."
			return 200
		}
		entry.Outcome = "Test passed"
		page.Message = fmt.Sprintf("TV time · 20 minutes · %.2f seconds. No timer started.", time.Since(start).Seconds())
		return 200
	}
	return v.login(r, page, action, provider)
}

func (v *voiceService) login(r *http.Request, page *voiceView, action, provider string) int {
	paths := map[string]string{"login": "/login/start", "status": "/login/status", "finish": "/login/finish"}
	path := paths[action]
	if path == "" {
		return 400
	}
	body := map[string]string{"actor": r.Header.Get("Tailscale-User-Login"), "provider": provider}
	if action == "finish" {
		code := strings.TrimSpace(r.PostForm.Get("code"))
		if provider != "claude" || code == "" || len(code) > 2048 {
			return 400
		}
		body["code"] = code
	}
	var reply loginResponse
	if v.call(r.Context(), path, body, &reply) != nil {
		page.Message = "The voice service is unavailable."
		return 503
	}
	page.Message = map[string]string{"codex": "Codex", "claude": "Claude"}[provider] + " · "
	switch reply.State {
	case "connected":
		page.Message += "Connected"
		if provider == "codex" && v.enabled() {
			go v.warm(context.Background(), provider)
		}
	case "disconnected":
		page.Message += "Signed out"
	case "pending":
		if !loginLink(provider, reply.URL) {
			page.Message += "Waiting for sign-in. Check again shortly."
			return 200
		}
		page.Message += "Finish signing in with your own account."
		page.LoginProvider = provider
		page.Link = reply.URL
		if provider == "codex" {
			page.DeviceCode = reply.Code
		}
	default:
		page.Message += "Couldn’t sign in. Try again."
	}
	return 200
}

func loginLink(provider, raw string) bool {
	link, err := url.Parse(raw)
	if err != nil || link.Scheme != "https" || link.User != nil || link.Fragment != "" {
		return false
	}
	switch provider {
	case "codex":
		return raw == "https://auth.openai.com/codex/device"
	case "claude":
		return link.Host == "claude.ai" && link.EscapedPath() == "/oauth/authorize" && link.RawQuery != ""
	}
	return false
}
