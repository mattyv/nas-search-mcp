package main

import (
	"context"
	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routinecommand"
	"net"
	"net/http"
	"os"
	"time"
)

// The clock can only contact the two-command bridge, never the vendor API.
func (v *voiceService) vacuumReply(ctx context.Context, settings voiceSettings, entry *voiceEntry, req routinecommand.VoiceRequest, intent interpretation) (string, int) {
	socket := os.Getenv("ROUTINE_VACUUM_SOCKET")
	if !settings.Vacuum || socket == "" {
		entry.Outcome = "Vacuum unavailable"
		return "Vacuum controls are off.", 200
	}
	action := policy.VoiceVacuum(settings.Vacuum, intent.Action, intent.Name, intent.Minutes, req.Text)
	if action == "" {
		entry.Outcome = "Vacuum request refused"
		return "Please ask me to start the vacuum or send it to the dock.", 200
	}
	ctx, cancel := context.WithDeadline(ctx, entry.Started.Add(45*time.Second))
	defer cancel()
	if ctx.Err() != nil {
		entry.Outcome = "Vacuum request expired"
		return "That took too long. Please ask again.", 200
	}
	// Claim before dispatch. If the connection drops after movement starts,
	// a retry must never send another command, even after restarting the NAS.
	claimed, err := v.store.ClaimVacuum(ctx, req.CommandID)
	if err != nil {
		return "", 503
	}
	if !claimed {
		entry.Outcome = "Duplicate vacuum request"
		return "I already received that vacuum request.", 200
	}
	if !sendVacuum(ctx, socket, action) {
		entry.Outcome = "Vacuum · Unconfirmed"
		return "I couldn't confirm that. Please check the vacuum.", 200
	}
	if action == "dock" {
		entry.Outcome = "Vacuum · Dock accepted"
		return "I sent the vacuum back to its dock.", 200
	}
	entry.Outcome = "Vacuum · Start accepted"
	return "I asked the vacuum to start cleaning.", 200
}

func sendVacuum(ctx context.Context, socket, action string) bool {
	client := robotClient(socket)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://clock-vacuum/"+action, nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusNoContent
}
func robotClient(socket string) *http.Client {
	transport := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}
	return &http.Client{Transport: transport, Timeout: 22 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
