package main

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

func TestVacuumReadReply(t *testing.T) {
	image := vacuum.MapImage{MIMEType: "image/jpeg", Data: []byte("private")}
	for _, tc := range []struct {
		tool   string
		result any
		want   []string
	}{
		{"vacuum_status", vacuum.Status{Connected: true, State: "cleaning", Battery: 62, CurrentRoom: "Study", Error: "wheel_stuck"}, []string{"62%", "Study", "wheel stuck", "cleaning"}},
		{"vacuum_status", vacuum.Status{Connected: true, Docked: true, State: "charging_completed", Battery: 100}, []string{"docked", "100%"}},
		{"vacuum_status", vacuum.Status{Connected: false}, []string{"offline"}},
		{"vacuum_rooms", vacuum.RoomsResult{Rooms: []vacuum.Room{{Name: "Hall"}, {ID: 8}}}, []string{"Hall", "room 8"}},
		{"vacuum_details", vacuum.Details{Consumables: map[string]int{"main_brush": 55}, Station: map[string]string{"drying": "yes"}, Settings: map[string]string{"suction": "strong"}}, []string{"main brush 55%", "drying yes", "suction strong"}},
		{"vacuum_history", vacuum.HistoryResult{Entries: []vacuum.HistoryEntry{{Minutes: 16, AreaM2: 32, Status: "completed"}}}, []string{"16 minutes", "32 square metres", "completed"}},
		{"vacuum_map", image, []string{"map"}},
		{"vacuum_shortcuts", vacuum.ShortcutsResult{Shortcuts: []vacuum.Shortcut{{Name: "After dinner", Running: true}}}, []string{"After dinner", "running"}},
		{"vacuum_options", vacuum.OptionsResult{Options: []vacuum.Option{{Name: "child_lock", Current: "on"}}}, []string{"child lock on"}},
		{"vacuum_buttons", vacuum.ButtonsResult{Buttons: []vacuum.Button{{Name: "wash_mop"}}}, []string{"wash mop"}},
		{"vacuum_maps", vacuum.MapsResult{Maps: []vacuum.MapInfo{{Name: "Floor 1", Selected: true}}}, []string{"Floor 1", "selected"}},
		{"vacuum_room_options", vacuum.RoomOptionsResult{Options: []vacuum.Option{{Name: "passes", Current: "2"}}}, []string{"passes 2"}},
		{"vacuum_map_elements", vacuum.MapElements{"no_go_zones": {{1, 2, 3, 4}, {5, 6, 7, 8}}}, []string{"2 no go zones"}},
		{"vacuum_obstacles", vacuum.ObstaclesResult{Obstacles: []vacuum.Obstacle{{Index: 3, Type: "shoe"}}}, []string{"shoe", "3"}},
		{"vacuum_obstacle_photo", image, []string{"photo"}},
		{"vacuum_rooms", vacuum.RoomsResult{}, []string{"No rooms"}},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			got := vacuumReadReply(tc.tool, tc.result)
			for _, word := range tc.want {
				if !strings.Contains(got, word) {
					t.Errorf("%q missing %q", got, word)
				}
			}
			if strings.Contains(got, "private") || strings.Contains(got, "image/jpeg") {
				t.Fatal("raw image exposed")
			}
		})
	}
}

func TestVacuumReadReplyFitsTablet(t *testing.T) {
	name := "Living\nroom\x00\xff\u202e" + strings.Repeat("樂", 300)
	got := vacuumReadReply("vacuum_rooms", vacuum.RoomsResult{Rooms: []vacuum.Room{{Name: name}}})
	if len(got) > 200 || !utf8.ValidString(got) || !strings.Contains(got, "Living room") || strings.IndexFunc(got, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		t.Fatalf("invalid speech %q", got)
	}
}
