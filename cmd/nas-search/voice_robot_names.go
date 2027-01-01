package main

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

// Translate human-readable names against the current map. Never guess an ID,
// override an explicit target or silently drop one of the requested rooms.
func resolveRobotNames(ctx context.Context, c *vacuum.Client, tool string, args robotFields) error {
	switch tool {
	case "vacuum_shortcut":
		if args["shortcut_name"] != nil {
			return resolveShortcut(ctx, c, args)
		}
	case "vacuum_control", "vacuum_manage_rooms":
		if args["room_names"] != nil {
			return resolveRooms(ctx, c, args)
		}
		if tool == "vacuum_control" && args.text("action") == "go_to" && args["room_name"] != nil {
			return resolveRoom(ctx, c, args, true)
		}
	case "vacuum_settings", "vacuum_room_options", "vacuum_set_room_option":
		if args["room_name"] != nil {
			return resolveRoom(ctx, c, args, false)
		}
	}
	return nil
}

func resolveShortcut(ctx context.Context, c *vacuum.Client, args robotFields) error {
	name := strings.TrimSpace(args.text("shortcut_name"))
	if name == "" || args["id"] != nil {
		return vacuum.ErrInput
	}
	shortcuts, err := c.Shortcuts(ctx)
	if err != nil {
		return err
	}
	var matches []int
	for _, shortcut := range shortcuts.Shortcuts {
		if strings.EqualFold(name, strings.TrimSpace(shortcut.Name)) {
			matches = append(matches, shortcut.ID)
		}
	}
	id := policy.VacuumUniqueID(matches)
	if id == 0 {
		return vacuum.ErrInput
	}
	return args.replace("shortcut_name", "id", id)
}

func resolveRooms(ctx context.Context, c *vacuum.Client, args robotFields) error {
	var names []string
	if args["rooms"] != nil || !decodeRobotField(args["room_names"], &names) || len(names) == 0 || len(names) > 64 {
		return vacuum.ErrInput
	}
	rooms, err := c.Rooms(ctx)
	if err != nil {
		return err
	}
	ids := make([]int, len(names))
	for i, name := range names {
		room, err := namedRoom(rooms, name)
		if err != nil {
			return err
		}
		ids[i] = room.ID
	}
	return args.replace("room_names", "rooms", ids)
}

func resolveRoom(ctx context.Context, c *vacuum.Client, args robotFields, point bool) error {
	if args["room"] != nil || args["point"] != nil {
		return vacuum.ErrInput
	}
	rooms, err := c.Rooms(ctx)
	if err != nil {
		return err
	}
	room, err := namedRoom(rooms, args.text("room_name"))
	if err != nil {
		return err
	}
	if !point {
		return args.replace("room_name", "room", room.ID)
	}
	if room.Box == nil {
		return vacuum.ErrInput
	}
	return args.replace("room_name", "point", policy.VacuumRoomCentre(*room.Box))
}

func namedRoom(rooms vacuum.RoomsResult, name string) (vacuum.Room, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return vacuum.Room{}, vacuum.ErrInput
	}
	var matches []int
	var match vacuum.Room
	for _, room := range rooms.Rooms {
		if strings.EqualFold(name, strings.TrimSpace(room.Name)) {
			matches = append(matches, room.ID)
			match = room
		}
	}
	if policy.VacuumUniqueID(matches) == 0 {
		return vacuum.Room{}, vacuum.ErrInput
	}
	return match, nil
}

func (args robotFields) replace(name, key string, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	delete(args, name)
	args[key] = encoded
	return nil
}
