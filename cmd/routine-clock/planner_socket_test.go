package main

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPlannerSocketLifecycle(t *testing.T) {
	path := filepath.Join(shortSocketDir(t), "planner.sock")
	closeSocket, err := servePlannerSocket(path, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0660 || info.Mode()&os.ModeSocket == 0 {
		t.Fatalf("socket mode = %v", info.Mode())
	}
	closeSocket()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("socket remains: %v", err)
	}
}

func TestPlannerSocketRejectsUnsafePaths(t *testing.T) {
	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	if _, err := servePlannerSocket("relative.sock", handler); err == nil {
		t.Fatal("accepted relative socket path")
	}
	path := filepath.Join(t.TempDir(), "existing")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := servePlannerSocket(path, handler); err == nil {
		t.Fatal("replaced an existing file")
	}
	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != "keep" {
		t.Fatalf("existing file changed: %q %v", contents, err)
	}
}

func TestPlannerSocketRejectsActiveListener(t *testing.T) {
	path := filepath.Join(shortSocketDir(t), "planner.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if _, err := servePlannerSocket(path, http.NotFoundHandler()); err == nil {
		t.Fatal("replaced active socket")
	}
}

func shortSocketDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "rps-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestPlannerSocketOnlyStartsForPersistentClock(t *testing.T) {
	path := filepath.Join(shortSocketDir(t), "planner.sock")
	t.Setenv("ROUTINE_PLANNER_SOCKET", path)
	_, closeDemo, err := demoHandler("127.0.0.1:18085")
	if err != nil {
		t.Fatal(err)
	}
	closeDemo()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("preview created planner socket: %v", err)
	}
	_, closeParent, err := parentHandler(filepath.Join(t.TempDir(), "clock.db"), "https://clock.example", []string{"parent@example.net"}, time.Now, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); err != nil {
		t.Fatal(err)
	}
	closeParent()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("planner socket remains after shutdown: %v", err)
	}
}
