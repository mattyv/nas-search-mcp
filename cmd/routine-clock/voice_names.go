package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/mattyv/nas-search-mcp/internal/policy"
)

type robotNames struct {
	Name      string   `json:"name"`
	Rooms     []string `json:"rooms"`
	Shortcuts []string `json:"shortcuts"`
}

type robotContext struct {
	route, vocabulary, shortcut, text string
	names                             robotNames
}

// Only the serialized tablet handler reads this cache. The broker resolves
// names again against the current map immediately before executing a command.
func (v *voiceService) robotNames(ctx context.Context, socket string) robotNames {
	if time.Now().Before(v.refreshNames) {
		return v.names
	}
	ctx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://clock-vacuum/vocabulary", nil)
	if err != nil {
		return robotNames{}
	}
	res, err := robotClient(socket).Do(req)
	if err != nil {
		return robotNames{}
	}
	defer res.Body.Close()
	var names robotNames
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 512<<10)).Decode(&names) != nil {
		return robotNames{}
	}
	v.names = names
	v.refreshNames = time.Now().Add(time.Minute)
	return names
}

func (v *voiceService) prepareRobot(ctx context.Context, s voiceSettings, entry *voiceEntry) string {
	text := entry.Transcript
	socket := os.Getenv("ROUTINE_VACUUM_SOCKET")
	if !s.Vacuum || !s.FullVacuum || socket == "" {
		return text
	}
	names := v.robotNames(ctx, socket)
	route, index := policy.RobotRoute(text, names.Name, names.Rooms, names.Shortcuts)
	if route == "" {
		return text
	}
	r := &robotContext{route: route, names: names}
	entry.robot = r
	if index >= 0 {
		r.shortcut = names.Shortcuts[index]
	}
	if names.Rooms != nil && names.Shortcuts != nil {
		if data, err := json.Marshal(names); err == nil && len(data) <= 2400 {
			r.vocabulary = string(data)
		}
	}
	switch route {
	case "target":
		return "robot " + text
	case "named":
		return robotAlias(text, names.Name)
	}
	return text
}

// Preserve the transcript for history and the model. Substitute only complete
// device-name tokens for the existing final permission checks.
func robotAlias(text, name string) string {
	words := strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
	for i, w := range words {
		if strings.EqualFold(w, strings.TrimSpace(name)) {
			words[i] = "robot"
		}
	}
	return strings.Join(words, " ")
}

func shortcutStart(name string) interpretation {
	args, _ := json.Marshal(map[string]string{"action": "start", "shortcut_name": name})
	return interpretation{Action: "vacuum", Tool: "vacuum_shortcut", Args: args}
}

func (r *robotContext) clarify() string {
	reply := "Which room or cleaning shortcut should I use?"
	if len(r.names.Shortcuts) > 0 {
		options := reply + " Saved shortcuts include " + strings.Join(r.names.Shortcuts, ", ") + "."
		if validRobotSpeech(options) {
			return options
		}
	}
	return reply
}

func (entry *voiceEntry) permissionText() string {
	if entry.robot != nil {
		return entry.robot.text
	}
	return entry.Transcript
}
