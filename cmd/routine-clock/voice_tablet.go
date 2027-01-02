package main

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/mattyv/nas-search-mcp/internal/routinecommand"
)

func (v *voiceService) tablet(instance, device string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "POST required", 405)
			return
		}
		entry := &voiceEntry{Started: time.Now(), Source: device, Outcome: "Invalid request"}
		defer v.record(r.Context(), entry)
		settings := v.current()
		if !settings.Enabled || v.token() == "" {
			entry.finish(403)
			http.Error(w, "Voice disabled", 403)
			return
		}
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
			http.Error(w, "Expected JSON", 415)
			return
		}
		req, ok := routinecommand.DecodeVoice(http.MaxBytesReader(w, r.Body, 4096))
		if !ok {
			http.Error(w, "Invalid voice request", 400)
			return
		}
		entry.Transcript = req.Text
		if req.Instance != instance {
			entry.finish(409)
			http.Error(w, "Refresh clock", 409)
			return
		}
		select {
		case v.busy <- struct{}{}:
			defer func() { <-v.busy }()
		default:
			entry.finish(429)
			http.Error(w, "Voice busy", 429)
			return
		}
		allowVoiceResponse(w, 2*voiceAttempt)
		reply, status := v.process(r.Context(), settings, entry, req)
		entry.finish(status)
		if status != 200 {
			http.Error(w, "Check the clock and try again.", status)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Version int    `json:"version"`
			Reply   string `json:"reply"`
		}{1, reply})
	})
}

func (v *voiceService) process(ctx context.Context, s voiceSettings, entry *voiceEntry, req routinecommand.VoiceRequest) (string, int) {
	before, err := v.store.Snapshot(ctx)
	if err != nil {
		return "", 503
	}
	if before.Revision != req.Expected {
		return "", 409
	}
	pending := v.takeRobot()
	if policy.RobotConfirm(req.Text) {
		return v.confirmRobot(ctx, s, entry, req, pending)
	}
	current := ""
	if before.Current != nil {
		current = before.Current.Plan.Name
	}
	req.Text = v.prepareRobot(ctx, s, entry)
	if entry.robot != nil {
		entry.robot.text = req.Text
		defer func() { entry.robot = nil }()
	}
	intent, err := v.resolve(ctx, s, entry, current)
	if err != nil {
		return "", 503
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if ctx.Err() != nil || v.settings != s || v.token() == "" {
		return "", 409
	}
	state, err := v.store.Snapshot(ctx)
	if err != nil {
		return "", 503
	}
	if state.Revision != req.Expected {
		return "", 409
	}
	if intent.Action == "vacuum" {
		return v.robotReply(ctx, s, entry, req, intent)
	}
	if entry.robot != nil && (entry.robot.route == "target" || intent.Action == "clarify") {
		entry.Outcome = "Vacuum clarification needed"
		return entry.robot.clarify(), 200
	}
	if intent.Action == "vacuum_start" || intent.Action == "vacuum_dock" {
		return v.vacuumReply(ctx, s, entry, req, intent)
	}
	action := policy.VoiceAction(intent.Action, intent.Name, intent.Minutes, current)
	cmd := routine.Command{ID: "voice-" + req.CommandID, Actor: "Voice on " + entry.Source, Device: "clock-voice", Choice: action, Expected: req.Expected}
	entry.Outcome = "Clarification needed"
	switch action {
	case "query":
		entry.Outcome = "Time check"
		return spokenTime(state), 200
	case "start":
		if strings.IndexFunc(intent.Name, unicode.IsControl) >= 0 {
			return "Please say the activity and time again.", 200
		}
		cmd.Plan = routine.Plan{Name: intent.Name, Duration: intent.Minutes * 60000}
		return entry.receipt("Start", fmt.Sprintf("%s for %s.", intent.Name, minuteWords(intent.Minutes)), func() (routine.Result, error) { return v.store.Apply(ctx, cmd) })
	case "extend":
		cmd.Plan.Duration = intent.Minutes * 60000
		return entry.receipt("Extend", "Added "+minuteWords(intent.Minutes)+".", func() (routine.Result, error) { return v.store.Adjust(ctx, cmd) })
	case "cancel":
		return entry.receipt("Stop", "Timer stopped.", func() (routine.Result, error) { return v.store.Adjust(ctx, cmd) })
	default:
		if state.Current != nil {
			return "A timer is running. What would you like to do?", 200
		}
		return "Which activity, and for how many minutes?", 200
	}
}

func minuteWords(n int64) string {
	if n == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", n)
}
func (entry *voiceEntry) receipt(action, reply string, apply func() (routine.Result, error)) (string, int) {
	result, err := apply()
	if err != nil {
		return "", 503
	}
	switch result.Status {
	case "applied":
		entry.Outcome = action + " · Applied"
		return reply, 200
	case "overlap":
		entry.Outcome = "Schedule conflict"
		return "That would overlap a planned routine.", 200
	case "invalid":
		entry.Outcome = "Change refused"
		return "I can’t change that timer.", 200
	default:
		return "", 409
	}
}

func spokenTime(state routine.State) string {
	if state.Current == nil {
		return "No timer is running."
	}
	if state.Current.Plan.Untimed {
		return state.Current.Plan.Name + " has no timer."
	}
	_, mins := policy.Countdown(state.Now, state.Current.Ends)
	return fmt.Sprintf("%s left for %s.", minuteWords(int64(mins)), state.Current.Plan.Name)
}
