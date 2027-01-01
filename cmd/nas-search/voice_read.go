package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

// Speak only display fields. Never send media, geometry or a raw response to the tablet.
func vacuumReadReply(tool string, result any) string {
	return tabletSpeech(vacuumSummary(tool, result))
}

func vacuumSummary(tool string, result any) string {
	switch v := result.(type) {
	case vacuum.Status:
		return vacuumStatusSpeech(v)
	case vacuum.Details:
		return vacuumDetailsSpeech(v)
	case vacuum.HistoryResult:
		return spokenList("cleaning runs", v.Entries, func(entry vacuum.HistoryEntry) string {
			return fmt.Sprintf("%d minutes covering %d square metres %s", entry.Minutes, entry.AreaM2, entry.Status)
		})
	case vacuum.RoomsResult:
		return spokenList("rooms", v.Rooms, func(room vacuum.Room) string {
			return namedItem(room.Name, "room", room.ID)
		})
	case vacuum.ShortcutsResult:
		return spokenList("shortcuts", v.Shortcuts, func(s vacuum.Shortcut) string {
			name := namedItem(s.Name, "shortcut", s.ID)
			if s.Running {
				return name + " is running"
			}
			return name
		})
	case vacuum.OptionsResult:
		return spokenList("settings", v.Options, spokenOption)
	case vacuum.RoomOptionsResult:
		return spokenList("room settings", v.Options, spokenOption)
	case vacuum.ButtonsResult:
		return spokenList("buttons", v.Buttons, func(b vacuum.Button) string { return b.Name })
	case vacuum.MapsResult:
		return spokenList("maps", v.Maps, func(m vacuum.MapInfo) string {
			name := namedItem(m.Name, "map", m.ID)
			if m.Selected {
				return name + " is selected"
			}
			return name
		})
	case vacuum.MapElements:
		return spokenList("map features", slices.Sorted(maps.Keys(v)), func(kind string) string {
			return fmt.Sprintf("%d %s", len(v[kind]), kind)
		})
	case vacuum.ObstaclesResult:
		return spokenList("obstacles", v.Obstacles, func(o vacuum.Obstacle) string {
			return fmt.Sprintf("number %d, %s", o.Index, o.Type)
		})
	case vacuum.MapImage:
		if tool == "vacuum_obstacle_photo" {
			return "The obstacle photo is available. Open the vacuum app to see it."
		}
		return "The map is available. Open the vacuum app to see it."
	}
	return "I couldn't read that vacuum result."
}

func vacuumStatusSpeech(s vacuum.Status) string {
	if !s.Connected {
		return "The vacuum is offline."
	}
	parts := []string{fmt.Sprintf("Battery %d%%", s.Battery)}
	if s.Error != "" {
		parts = append(parts, "Error reported, "+s.Error)
	}
	if s.Docked {
		parts = append(parts, "The vacuum is docked")
	}
	if s.State != "" {
		parts = append(parts, s.State)
	}
	if s.CurrentRoom != "" {
		parts = append(parts, "Room, "+s.CurrentRoom)
	}
	if s.Suction != "" {
		parts = append(parts, "Suction, "+s.Suction)
	}
	if s.CleaningMinutes > 0 {
		parts = append(parts, fmt.Sprintf("%d square metres in %d minutes", s.CleanedAreaM2, s.CleaningMinutes))
	}
	return strings.Join(parts, ". ") + "."
}

func vacuumDetailsSpeech(d vacuum.Details) string {
	var parts []string
	for _, key := range slices.Sorted(maps.Keys(d.Consumables)) {
		parts = append(parts, fmt.Sprintf("%s %d%%", key, d.Consumables[key]))
	}
	for _, group := range []map[string]string{d.Station, d.Settings} {
		for _, key := range slices.Sorted(maps.Keys(group)) {
			parts = append(parts, key+" "+group[key])
		}
	}
	if len(parts) == 0 {
		return "No vacuum details are available."
	}
	return strings.Join(parts, ", ") + "."
}

func namedItem(name, kind string, id int) string {
	if strings.TrimSpace(name) == "" {
		return fmt.Sprintf("%s %d", kind, id)
	}
	return name
}

func spokenOption(option vacuum.Option) string { return option.Name + " " + option.Current }

func spokenList[T any](label string, items []T, render func(T) string) string {
	if len(items) == 0 {
		return "No " + label + " found."
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = strings.TrimSpace(render(item))
	}
	return "I found these " + label + ". " + strings.Join(parts, ", ") + "."
}

// Android limits replies to 200 code points. A byte cap also bounds the bridge payload.
func tabletSpeech(text string) string {
	const limit = 200
	const ending = "…"
	clean := strings.Join(strings.FieldsFunc(text, func(r rune) bool {
		return r == '_' || !unicode.IsPrint(r) || r == unicode.ReplacementChar
	}), " ")
	if len(clean) <= limit {
		return clean
	}
	return strings.ToValidUTF8(clean[:limit-len(ending)], "") + ending
}
