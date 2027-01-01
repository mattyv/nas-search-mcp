// Command routine-clock serves the private clock on loopback behind Tailscale
// Serve. The separate -demo mode can only access a fresh temporary database.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/googleevents"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/mattyv/nas-search-mcp/internal/routinecommand"
	"github.com/mattyv/nas-search-mcp/internal/routinedisplay"
	"github.com/mattyv/nas-search-mcp/internal/routinemcp"
	"github.com/mattyv/nas-search-mcp/internal/routineweb"
)

func main() {
	demo := flag.Bool("demo", false, "use disposable data and a simulated parent on this computer")
	flag.Parse()
	if err := run(*demo); err != nil {
		log.Fatal(err)
	}
}

func run(demo bool) error {
	address, err := loopbackAddress(demo, os.Getenv("ROUTINE_PORT"))
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	host := listener.Addr().String()
	handler, cleanup, err := configure(demo, host)
	if err != nil {
		return err
	}
	defer cleanup()
	if demo {
		fmt.Printf("Temporary Routine Clock preview http://%s/\n", host)
	} else {
		fmt.Printf("Private Routine Clock listening on %s\n", host)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(timeout)
	}
}

func configure(demo bool, host string) (http.Handler, func(), error) {
	if demo {
		return demoHandler(host)
	}
	path := os.Getenv("ROUTINE_DB")
	if !filepath.IsAbs(path) {
		return nil, nil, errors.New("set ROUTINE_DB to a dedicated absolute SQLite file path")
	}
	parents := strings.Split(os.Getenv("ROUTINE_PARENTS"), ",")
	for i := range parents {
		parents[i] = strings.TrimSpace(parents[i])
	}
	token := os.Getenv("ROUTINE_DISPLAY_TOKEN")
	if token != "" && len(token) < 32 {
		return nil, nil, errors.New("ROUTINE_DISPLAY_TOKEN must contain at least 32 bytes")
	}
	return parentHandler(path, os.Getenv("ROUTINE_ORIGIN"), parents, time.Now, token)
}
func parentHandler(path, origin string, parents []string, now func() time.Time, token string) (http.Handler, func(), error) {
	store, err := routine.Open(path, now)
	if err != nil {
		return nil, nil, err
	}
	connection := privateCalendar(store, path, now)
	updates := newUpdateStore(path + ".apk")
	voice := newVoice(store, path)
	h, err := parentRoutes(store, origin, parents, token, connection, updates, voice)
	if err == nil {
		h, err = withTablets(store, h, token, os.Getenv("ROUTINE_TABLETS_FILE"), updates, voice)
	}
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	stopPlanner := func() {}
	if socket := os.Getenv("ROUTINE_PLANNER_SOCKET"); socket != "" {
		stopPlanner, err = servePlannerSocket(socket, routinemcp.PlannerHandler(store))
		if err != nil {
			store.Close()
			return nil, nil, err
		}
	}
	if voice.enabled() {
		go voice.warm(context.Background(), voice.current().Provider)
	}
	stopCalendar := watchCalendar(store)
	return h, func() { stopPlanner(); stopCalendar() }, nil
}

func parentRoutes(store *routine.Store, origin string, parents []string, token string, connection routineweb.GoogleLink, updates, voice http.Handler) (http.Handler, error) {
	h, err := routineweb.NewWithParentTools(store, origin, parents, connection, updates, voice)
	if err != nil {
		return nil, err
	}
	display := routinedisplay.New(store, token)
	routes := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == routinedisplay.Path:
			display.ServeHTTP(w, r)
		case len(r.Header.Values("Authorization")) != 0:
			// A display credential never grants the demo's simulated parent identity.
			http.Error(w, "Parent access required.", http.StatusForbidden)
		default:
			h.ServeHTTP(w, r)
		}
	})
	return routes, nil
}

// The preview simulates the trusted proxy. Neither a caller-provided identity
// nor any persistent database configuration can enter this path.
func demoHandler(host string) (http.Handler, func(), error) {
	const origin = routineweb.PreviewOrigin
	const actor = "preview@example.invalid"
	const displayToken = "local-preview-only"
	dir, err := os.MkdirTemp("", "routine-preview-")
	if err != nil {
		return nil, nil, err
	}
	store, err := routine.Open(filepath.Join(dir, "demo.db"), time.Now)
	if err != nil {
		os.RemoveAll(dir)
		return nil, nil, err
	}
	cleanup := func() { store.Close(); os.RemoveAll(dir) }
	configureCalendar(store, true, googleevents.List)
	h, err := parentRoutes(store, origin, []string{actor}, displayToken, nil, nil, nil)
	if err != nil {
		cleanup()
		return nil, nil, err
	}
	tablet := routinecommand.New(store)
	offline := routinedisplay.Offline(store, displayToken, tablet.Instance())
	assistant := routinemcp.Demo(store, os.Getenv("ROUTINE_DEMO_MCP_TOKEN"))
	local := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Local preview only", http.StatusForbidden)
			return
		}
		if r.URL.Path == routinedisplay.OfflinePath {
			offline.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == routinemcp.Path {
			assistant.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == routinecommand.Commands || r.URL.Path == routinecommand.Review {
			tablet.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodPost && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Local preview only", http.StatusForbidden)
			return
		}
		r.Header.Set("Tailscale-User-Login", actor)
		r.Header.Set("Origin", origin)
		h.ServeHTTP(w, r)
	})
	return local, cleanup, nil
}

func loopbackAddress(demo bool, port string) (string, error) {
	if demo {
		return "127.0.0.1:0", nil
	}
	if port == "" {
		port = "8085"
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", errors.New("invalid ROUTINE_PORT")
	}
	return net.JoinHostPort("127.0.0.1", port), nil
}
