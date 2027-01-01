package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

func serveVacuumOperation(w http.ResponseWriter, r *http.Request, client *vacuum.Client) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	tool, args, err := decodeRobotOperation(body)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	out, err := callRobot(r.Context(), client, tool, args)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	reply := robotReply(tool, args, out)
	if reply == "" {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"reply": reply})
}

// Dispatch only to typed vacuum methods, never through the general MCP server.
// Each method checks its inputs against the verified core before any mutation.
func callRobot(ctx context.Context, c *vacuum.Client, tool string, args robotFields) (any, error) {
	if err := resolveRobotNames(ctx, c, tool, args); err != nil {
		return nil, err
	}
	switch tool {
	case "vacuum_control":
		return robotCall(ctx, args, c.Command)
	case "vacuum_history":
		return robotCall(ctx, args, c.History)
	case "vacuum_settings":
		return robotCall(ctx, args, c.Setting)
	case "vacuum_drive":
		return robotCall(ctx, args, c.Move)
	case "vacuum_shortcut":
		return robotCall(ctx, args, c.Shortcut)
	case "vacuum_options":
		return robotCall(ctx, args, c.Options)
	case "vacuum_set_option":
		return robotCall(ctx, args, c.SetOption)
	case "vacuum_press":
		return robotCall(ctx, args, c.Press)
	case "vacuum_manage_map":
		return robotCall(ctx, args, c.ManageMap)
	case "vacuum_manage_rooms":
		return robotCall(ctx, args, c.ManageRooms)
	case "vacuum_room_options":
		return robotCall(ctx, args, c.RoomOptions)
	case "vacuum_set_room_option":
		return robotCall(ctx, args, c.SetRoomOption)
	case "vacuum_edit_map":
		return robotCall(ctx, args, c.EditMap)
	case "vacuum_patrol":
		return robotCall(ctx, args, c.Patrol)
	}
	if enabled("NAS_VACUUM_CAMERA", false) {
		switch tool {
		case "vacuum_ignore_obstacle":
			return robotCall(ctx, args, c.IgnoreObstacle)
		case "vacuum_obstacle_photo":
			return robotCall(ctx, args, c.ObstaclePhoto)
		case "vacuum_obstacles":
			if len(args) == 0 {
				return c.Obstacles(ctx)
			}
		}
	}
	if len(args) != 0 {
		return nil, vacuum.ErrInput
	}
	switch tool {
	case "vacuum_status":
		return c.Status(ctx)
	case "vacuum_rooms":
		return c.Rooms(ctx)
	case "vacuum_details":
		return c.Details(ctx)
	case "vacuum_map":
		return c.Map(ctx)
	case "vacuum_shortcuts":
		return c.Shortcuts(ctx)
	case "vacuum_buttons":
		return c.Buttons(ctx)
	case "vacuum_maps":
		return c.Maps(ctx)
	case "vacuum_map_elements":
		return c.MapElements(ctx)
	}
	return nil, vacuum.ErrInput
}

func robotCall[Input, Output any](ctx context.Context, args robotFields, call func(context.Context, Input) (Output, error)) (any, error) {
	var in Input
	if !args.decode(&in) {
		return nil, vacuum.ErrInput
	}
	return call(ctx, in)
}

func robotReply(tool string, args robotFields, out any) string {
	result, write := out.(vacuum.CommandResult)
	if !write {
		return vacuumReadReply(tool, out)
	}
	if !result.Accepted {
		return ""
	}
	switch tool {
	case "vacuum_control":
		return controlReply[args.text("action")]
	case "vacuum_shortcut":
		return map[string]string{"start": "Starting the vacuum shortcut.", "rename": "Shortcut renamed.", "delete": "Shortcut deleted."}[args.text("action")]
	case "vacuum_drive":
		return "The vacuum accepted the movement."
	case "vacuum_settings", "vacuum_set_option":
		return "Vacuum setting updated."
	case "vacuum_set_room_option":
		return "Room setting updated."
	case "vacuum_press":
		return "The vacuum accepted the button press."
	case "vacuum_patrol":
		return "Starting the vacuum patrol."
	case "vacuum_ignore_obstacle":
		return "Obstacle preference updated."
	case "vacuum_manage_map":
		return "The vacuum accepted the map change."
	case "vacuum_manage_rooms":
		return "Room changes accepted."
	case "vacuum_edit_map":
		return "Map edits accepted."
	}
	return ""
}

var controlReply = map[string]string{
	"start":         "Starting the vacuum.",
	"dock":          "Sending the vacuum back to its dock.",
	"pause":         "Pausing the vacuum.",
	"stop":          "Stopping the vacuum.",
	"locate":        "Asking the vacuum to play a sound.",
	"clean_rooms":   "Sending the vacuum to clean the selected rooms.",
	"clean_zones":   "Sending the vacuum to clean the selected zones.",
	"clean_spot":    "Sending the vacuum to clean that spot.",
	"go_to":         "Sending the vacuum to that location.",
	"empty_dustbin": "Emptying the dustbin.",
	"wash_mops":     "Washing the mop pads.",
	"dry_mops":      "Drying the mop pads.",
	"stop_drying":   "Stopping the mop dryer.",
}
