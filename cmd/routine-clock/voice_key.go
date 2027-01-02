package main

import (
	"context"
	"net/http"
	"regexp"
	"strings"
)

var claudeKeyFormat = regexp.MustCompile(`^sk-ant-[a-zA-Z0-9_-]{16,505}$`)

// Only the private worker persists credentials. Never display a worker response verbatim.
func (v *voiceService) keyRequest(ctx context.Context, path, key string) (string, error) {
	body := map[string]string{"provider": "claude"}
	if key != "" {
		body["key"] = key
	}
	var reply struct{ State string }
	err := v.call(ctx, path, body, &reply)
	if err != nil || (reply.State != "connected" && reply.State != "disconnected") {
		return "", unavailable
	}
	return reply.State, nil
}

func (v *voiceService) requireClaudeKey(ctx context.Context, page *voiceView) int {
	state, err := v.keyRequest(ctx, "/key/status", "")
	if err != nil {
		page.Message = "Couldn’t check the API key. Settings unchanged."
		return http.StatusServiceUnavailable
	}
	if state != "connected" {
		page.Message = "Save a Claude API key before selecting an API model."
		return http.StatusBadRequest
	}
	return http.StatusOK
}

func (v *voiceService) keyAction(r *http.Request, page *voiceView, action, provider string) int {
	if provider != "claude" {
		return http.StatusBadRequest
	}
	var path, key string
	switch action {
	case "keySave":
		path = "/key/save"
		key = strings.TrimSpace(r.PostForm.Get("apiKey"))
		if !claudeKeyFormat.MatchString(key) {
			page.Message = "Enter a Claude API key from your Anthropic workspace."
			return http.StatusBadRequest
		}
	case "keyRemove":
		if r.PostForm.Get("confirm") != "on" {
			page.Message = "Confirm removal first."
			return http.StatusBadRequest
		}
		path = "/key/remove"
	case "keyStatus":
		path = "/key/status"
	default:
		return http.StatusBadRequest
	}
	state, err := v.keyRequest(r.Context(), path, key)
	if err != nil {
		page.Message = "Couldn’t access the private key store. Check the voice service."
		return http.StatusServiceUnavailable
	}
	switch {
	case action == "keySave" && state == "connected":
		page.Message = "API key saved. Select an API model, save settings and test it."
	case action == "keyRemove" && state == "disconnected":
		page.Message = "API key removed from the NAS. Revoke it in the Claude Console too."
	case action != "keyStatus":
		page.Message = "Couldn’t confirm the key change."
		return http.StatusServiceUnavailable
	case state == "connected":
		page.Message = "Claude API key is stored. Test the selected API model to verify access."
	default:
		page.Message = "No Claude API key is stored."
	}
	return http.StatusOK
}
