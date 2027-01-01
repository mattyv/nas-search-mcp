package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func clockSocketPath(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "clock-vacuum-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	// macOS inherits the system group from /tmp and silently clears setgid.
	if err := os.Chown(dir, -1, os.Getgid()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, os.ModeSetgid|0750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "clock.sock")
	t.Setenv("NAS_CLOCK_VACUUM_SOCKET", path)
	return path
}

func TestClockVacuumBridge(t *testing.T) {
	path := clockSocketPath(t)
	brokerPath := filepath.Join(filepath.Dir(path), "test-broker.sock")
	t.Setenv("NAS_VACUUM_ENABLED", "true")
	t.Setenv("NAS_VACUUM_SOCKET", brokerPath)
	listener, err := net.Listen("unix", brokerPath)
	if err != nil {
		t.Fatal(err)
	}
	actions := make(chan string, 10)
	responses := make(chan string, 4)
	for _, response := range []string{`{"accepted":true,"message":"cleaning"}`, `{"accepted":true,"message":"docking"}`, `{"accepted":false,"message":"offline"}`, `bad`} {
		responses <- response
	}
	close(responses)
	broker := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var command struct{ Action string }
		if r.Method != "POST" || r.URL.Path != "/command" || json.NewDecoder(r.Body).Decode(&command) != nil {
			t.Error("unexpected broker request")
		}
		actions <- command.Action
		w.Write([]byte(<-responses))
	})}
	go broker.Serve(listener)
	defer broker.Close()

	stop, err := serveClockVacuum(false)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0660 {
		t.Fatalf("mode %v", info.Mode())
	}
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}}
	defer client.CloseIdleConnections()
	for _, tc := range []struct {
		method, path, body string
		status             int
		action             string
	}{
		{"GET", "/start", "", 404, ""},
		{"GET", "/vocabulary", "", 404, ""},
		{"POST", "/vocabulary?foo=1", "", 404, ""},
		{"POST", "/vocabulary", "{}", 400, ""},
		{"POST", "/pause", "", 404, ""},
		{"POST", "/setting", "", 404, ""},
		{"POST", "/dock?foo=1", "", 404, ""},
		{"POST", "/%73tart", "", 404, ""},
		{"POST", "/start", "{}", 400, ""},
		{"POST", "/start", "", 204, "start"},
		{"POST", "/dock", "", 204, "dock"},
		{"POST", "/start", "", 502, "start"},
		{"POST", "/dock", "", 502, "dock"},
	} {
		req, err := http.NewRequest(tc.method, "http://clock"+tc.path, strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != tc.status {
			t.Errorf("%+v got %d", tc, res.StatusCode)
		}
		var got string
		select {
		case got = <-actions:
		default:
		}
		if got != tc.action || len(actions) != 0 {
			t.Fatalf("%+v sent %q to broker or more than one action", tc, got)
		}
	}
}

func TestClockVacuumOptIn(t *testing.T) {
	path := clockSocketPath(t)
	for _, tc := range []struct {
		enabled, socket string
		stdio           bool
	}{{"true", "", false}, {"false", path, false}, {"true", path, true}} {
		t.Setenv("NAS_VACUUM_ENABLED", tc.enabled)
		t.Setenv("NAS_CLOCK_VACUUM_SOCKET", tc.socket)
		stop, err := serveClockVacuum(tc.stdio)
		if err != nil {
			t.Fatal(err)
		}
		defer stop()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("socket opened when disabled")
		}
	}
}

func TestClockVacuumRefusesExistingFile(t *testing.T) {
	path := clockSocketPath(t)
	t.Setenv("NAS_VACUUM_ENABLED", "true")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if stop, err := serveClockVacuum(false); err == nil {
		stop()
		t.Fatal("expected failure")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "keep" {
		t.Fatal("existing file changed")
	}
}

func TestClockVacuumSocketRecovery(t *testing.T) {
	path := clockSocketPath(t)
	if err := os.Chmod(filepath.Dir(path), os.ModeSetgid|0755); err != nil {
		t.Fatal(err)
	}
	if l, err := listenClockVacuum(path); err == nil {
		l.Close()
		t.Fatal("accepted a public IPC directory")
	}
	if err := os.Chmod(filepath.Dir(path), os.ModeSetgid|0750); err != nil {
		t.Fatal(err)
	}
	first, err := listenClockVacuum(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if duplicate, err := listenClockVacuum(path); err == nil {
		duplicate.Close()
		t.Fatal("replaced a live socket")
	}
	first.(*net.UnixListener).SetUnlinkOnClose(false)
	first.Close()
	recovered, err := listenClockVacuum(path)
	if err != nil {
		t.Fatal(err)
	}
	recovered.Close()
}
