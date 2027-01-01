package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/vacuum"
)

// Only the clock shares this directory. Never register these routes on an
// HTTP listener or give the clock direct access to the full vacuum broker.
func serveClockVacuum(stdio bool) (func(), error) {
	path := os.Getenv("NAS_CLOCK_VACUUM_SOCKET")
	if stdio || path == "" {
		return func() {}, nil
	}
	client, err := configuredVacuum()
	if err != nil || client == nil {
		return func() {}, err
	}
	listener, err := listenClockVacuum(path)
	if err != nil {
		return nil, err
	}
	server := &http.Server{
		Handler: clockVacuumHandler(client), ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout: 5 * time.Second, WriteTimeout: 25 * time.Second, IdleTimeout: 10 * time.Second,
		MaxHeaderBytes: 4096,
	}
	go server.Serve(listener)
	return func() { server.Close() }, nil
}

func clockVacuumHandler(client *vacuum.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var command vacuum.CommandInput
		switch {
		case r.Method == http.MethodPost && r.RequestURI == "/operation":
			serveVacuumOperation(w, r, client)
			return
		case r.Method == http.MethodPost && r.RequestURI == "/vocabulary":
			serveVacuumVocabulary(w, r, client)
			return
		case r.Method == http.MethodPost && r.RequestURI == "/start":
			command.Action = "start"
		case r.Method == http.MethodPost && r.RequestURI == "/dock":
			command.Action = "dock"
		default:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		result, err := client.Command(r.Context(), command)
		if err != nil || !result.Accepted {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

// Expose only names to the clock. Preserve duplicates for ambiguity checks.
type vacuumVocabulary struct {
	Name      string   `json:"name"`
	Shortcuts []string `json:"shortcuts"`
	Rooms     []string `json:"rooms"`
}

func serveVacuumVocabulary(w http.ResponseWriter, r *http.Request, client *vacuum.Client) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	names, err := readVacuumVocabulary(ctx, client)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(names)
}

// Share one deadline and keep successful reads when another endpoint fails.
func readVacuumVocabulary(ctx context.Context, client *vacuum.Client) (vacuumVocabulary, error) {
	var status vacuum.Status
	var shortcuts vacuum.ShortcutsResult
	var rooms vacuum.RoomsResult
	var statusErr, shortcutsErr, roomsErr error
	var reads sync.WaitGroup
	reads.Go(func() { status, statusErr = client.Status(ctx) })
	reads.Go(func() { shortcuts, shortcutsErr = client.Shortcuts(ctx) })
	reads.Go(func() { rooms, roomsErr = client.Rooms(ctx) })
	reads.Wait()
	if statusErr != nil && shortcutsErr != nil && roomsErr != nil {
		return vacuumVocabulary{}, errors.Join(statusErr, shortcutsErr, roomsErr)
	}

	names := vacuumVocabulary{Name: status.Name, Shortcuts: []string{}, Rooms: []string{}}
	for _, shortcut := range shortcuts.Shortcuts {
		names.Shortcuts = append(names.Shortcuts, strings.TrimSpace(shortcut.Name))
	}
	for _, room := range rooms.Rooms {
		names.Rooms = append(names.Rooms, strings.TrimSpace(room.Name))
	}
	return names, nil
}

func listenClockVacuum(path string) (net.Listener, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, errors.New("clock vacuum requires an absolute socket path")
	}
	directory, err := os.Lstat(filepath.Dir(path))
	if err != nil || !directory.IsDir() || directory.Mode()&os.ModeSetgid == 0 || directory.Mode().Perm() != 0750 {
		return nil, errors.New("clock vacuum requires a dedicated setgid directory with mode 2750")
	}
	if err := removeStaleVacuumSocket(path); err != nil {
		return nil, err
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0660); err != nil {
		listener.Close()
		return nil, err
	}
	return listener, nil
}

func removeStaleVacuumSocket(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return errors.New("refusing to replace a non-socket")
	}
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		conn.Close()
		return errors.New("clock vacuum socket already in use")
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	return os.Remove(path)
}
