package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const historySize = 30

// Store only authenticated timer transcripts and fixed diagnostic labels.
// Never serialize a full HTTP request, provider output, credentials or login form.
type voiceEntry struct {
	robot                       *robotContext
	Started                     time.Time
	Source, Transcript, Outcome string
	Attempts                    []string
	Elapsed                     string
}

type voiceHistory struct {
	Entries     []voiceEntry
	Unavailable bool
}

func (e voiceEntry) LocalTime() string {
	return e.Started.In(time.FixedZone("HKT", 8*3600)).Format("2 Jan · 3:04:05 PM")
}

func durationLabel(t time.Time) string { return fmt.Sprintf("%.2f s", time.Since(t).Seconds()) }

func (e *voiceEntry) attempt(provider, model string, start time.Time, err error) {
	label := map[string]string{"codex": "Codex", "claude": "Claude"}[provider]
	result := "Responded"
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		result = "Timed out"
	case errors.Is(err, context.Canceled):
		result = "Disconnected"
	case errors.Is(err, providerFailure):
		result = "Provider error"
	case err != nil:
		result = "Service unavailable"
	}
	e.Attempts = append(e.Attempts, label+" · "+result+" · "+durationLabel(start)+" · "+model)
}

func (e *voiceEntry) finish(status int) {
	if status != 200 {
		e.Outcome = map[int]string{403: "Voice disabled", 409: "Clock changed", 429: "Busy", 503: "Unable to confirm"}[status]
	}
}

func (v *voiceService) record(ctx context.Context, e *voiceEntry) {
	e.Elapsed = durationLabel(e.Started)
	if ctx.Err() != nil {
		e.Outcome += " · Client disconnected"
	}
	v.historyMu.Lock()
	defer v.historyMu.Unlock()
	history := v.readHistory()
	if history.Unavailable {
		return
	}
	entries := append([]voiceEntry{*e}, history.Entries...)
	if len(entries) > historySize {
		entries = entries[:historySize]
	}
	v.historyWriteFailed = writeVoiceFile(v.path+".history", entries) != nil
}

func (v *voiceService) history() voiceHistory {
	v.historyMu.Lock()
	defer v.historyMu.Unlock()
	h := v.readHistory()
	h.Unavailable = h.Unavailable || v.historyWriteFailed
	return h
}

func (v *voiceService) readHistory() voiceHistory {
	var h voiceHistory
	path := v.path + ".history"
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return h
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 256*1024 {
		return voiceHistory{Unavailable: true}
	}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &h.Entries) != nil || len(h.Entries) > historySize {
		return voiceHistory{Unavailable: true}
	}
	return h
}
