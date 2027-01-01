package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routinecommand"
)

type robotOperation struct {
	Tool string          `json:"tool"`
	Args json.RawMessage `json:"args"`
}

type pendingRobot struct {
	operation robotOperation
	scope     string
	revision  int64
	created   time.Time
}

// The busy slot serializes tablet requests. Settings changes also invalidate
// pending confirmations. The confirmation phrase never goes to the model.
func (v *voiceService) takeRobot() *pendingRobot {
	v.mu.Lock()
	defer v.mu.Unlock()
	p := v.pendingRobot
	v.pendingRobot = nil
	return p
}

func (v *voiceService) confirmRobot(ctx context.Context, s voiceSettings, entry *voiceEntry, req routinecommand.VoiceRequest, p *pendingRobot) (string, int) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	if p == nil || !policy.RobotPending(s == v.settings && s.Enabled && s.Vacuum && s.FullVacuum && v.token() != "", p.scope == req.Instance, p.revision == req.Expected, time.Since(p.created).Milliseconds()) {
		entry.Outcome = "No pending vacuum action"
		return "There is no vacuum change waiting for confirmation.", 200
	}
	return v.runRobot(ctx, entry, req, p.operation)
}

func (v *voiceService) robotReply(ctx context.Context, s voiceSettings, entry *voiceEntry, req routinecommand.VoiceRequest, intent interpretation) (string, int) {
	entry.Outcome = "Vacuum request refused"
	var args map[string]any
	if intent.Minutes != 0 || intent.Name != "" || len(intent.Args) > 3000 || json.Unmarshal(intent.Args, &args) != nil || args == nil {
		return "Please repeat that vacuum request.", 200
	}
	action, _ := args["action"].(string)
	if entry.robot != nil && entry.robot.route == "target" && !policy.AllowedImplicitRobot(intent.Tool, action) {
		return entry.robot.clarify(), 200
	}
	op := robotOperation{intent.Tool, intent.Args}
	switch policy.RobotPermission(s.Vacuum && s.FullVacuum && os.Getenv("ROUTINE_VACUUM_SOCKET") != "", req.Text, op.Tool, action) {
	case "read", "send":
		return v.runRobot(ctx, entry, req, op)
	case "confirm":
		prompt := robotPrompt(op.Tool, args)
		if prompt == "" {
			return "Please ask for a shorter vacuum change.", 200
		}
		ok, err := v.store.ClaimVacuum(ctx, req.CommandID)
		if err != nil {
			return "", 503
		}
		if !ok {
			return "I already received that vacuum request.", 200
		}
		v.pendingRobot = &pendingRobot{op, req.Instance, req.Expected, time.Now()}
		entry.Outcome = "Vacuum confirmation requested"
		return prompt, 200
	default:
		return "I can't do that vacuum request.", 200
	}
}

func robotPrompt(tool string, args map[string]any) string {
	if tool == "vacuum_shortcut" && args["action"] == "start" {
		if name, ok := args["shortcut_name"].(string); ok {
			prompt := "Run " + name + "? Say confirm vacuum within 30 seconds."
			if validRobotSpeech(prompt) {
				return prompt
			}
		}
	}
	label := strings.TrimPrefix(tool, "vacuum_")
	detail, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	description := strings.NewReplacer("_", " ", "{", "", "}", "", "\"", "", "[", "(", "]", ")", ":", " ", ",", ", ").Replace(label + " " + string(detail))
	if tool == "vacuum_edit_map" {
		element, named := args["element"].(string)
		items, listed := args["items"].([]any)
		if !named || !listed || element == "" {
			return ""
		}
		description = fmt.Sprintf("replace all %s with %d entries", strings.ReplaceAll(element, "_", " "), len(items))
	}
	prompt := fmt.Sprintf("Vacuum %s. Say confirm vacuum within 30 seconds to proceed.", description)
	if !validRobotSpeech(prompt) {
		return ""
	}
	return prompt
}

func validRobotSpeech(reply string) bool {
	return strings.TrimSpace(reply) != "" && utf8.RuneCountInString(reply) <= 200 && strings.IndexFunc(reply, unicode.IsControl) < 0
}

func (v *voiceService) runRobot(ctx context.Context, entry *voiceEntry, req routinecommand.VoiceRequest, op robotOperation) (string, int) {
	ctx, cancel := context.WithDeadline(ctx, entry.Started.Add(45*time.Second))
	defer cancel()
	claimed, err := v.store.ClaimVacuum(ctx, req.CommandID)
	if err != nil {
		return "", 503
	}
	if !claimed {
		entry.Outcome = "Duplicate vacuum request"
		return "I already received that vacuum request.", 200
	}
	reply := operationReply(ctx, os.Getenv("ROUTINE_VACUUM_SOCKET"), op)
	if !validRobotSpeech(reply) {
		entry.Outcome = "Vacuum · Unconfirmed"
		return "I couldn't confirm that. Please check the vacuum.", 200
	}
	entry.Outcome = "Vacuum · " + strings.ReplaceAll(strings.TrimPrefix(op.Tool, "vacuum_"), "_", " ")
	return reply, 200
}

func operationReply(ctx context.Context, socket string, op robotOperation) string {
	body, err := json.Marshal(op)
	if err != nil {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://clock-vacuum/operation", bytes.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := robotClient(socket).Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	var result struct{ Reply string }
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&result) != nil {
		return ""
	}
	return result.Reply
}
