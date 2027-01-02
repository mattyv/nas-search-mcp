// Package routinedisplay exposes only the fields needed by a child display.
// The store handles expiry and queue progression using the shared clock rules.
package routinedisplay

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const Path = "/v1/display"

type Reader interface {
	Snapshot(context.Context) (routine.State, error)
}

// New requires a private proxy or a loopback-only disposable preview.
// An empty token disables the endpoint.
func New(store Reader, token string) http.Handler {
	expected := sha256.Sum256([]byte("Bearer " + token))
	enabled := token != ""
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch {
		case !enabled || r.URL.Path != Path:
			http.NotFound(w, r)
		case len(r.Header.Values("Tailscale-Funnel-Request")) != 0:
			http.Error(w, "Private clock only.", http.StatusForbidden)
		case !authorized(r, expected):
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Display credential required.", http.StatusUnauthorized)
		case r.Method != http.MethodGet:
			w.Header().Set("Allow", "GET")
			http.Error(w, "Read only.", http.StatusMethodNotAllowed)
		default:
			writeSnapshot(w, r, store)
		}
	})
}

func authorized(r *http.Request, expected [sha256.Size]byte) bool {
	if len(r.Header.Values("Authorization")) != 1 {
		return false
	}
	provided := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	return subtle.ConstantTimeCompare(provided[:], expected[:]) == 1
}

type display struct {
	Version  int       `json:"version"`
	Revision int64     `json:"revision"`
	Now      int64     `json:"nowMs"`
	Current  *activity `json:"current"`
	Next     *string   `json:"next"`
}

type activity struct {
	Name    string `json:"name"`
	Ends    int64  `json:"endsMs"`
	Untimed bool   `json:"untimed,omitempty"`
}

func writeSnapshot(w http.ResponseWriter, r *http.Request, store Reader) {
	state, err := store.Snapshot(r.Context())
	if err != nil {
		http.Error(w, "Clock unavailable.", http.StatusServiceUnavailable)
		return
	}
	output := display{Version: 1, Revision: state.Revision, Now: state.Now}
	if current := state.Current; current != nil {
		output.Current = &activity{Name: current.Plan.Name, Ends: current.Ends, Untimed: current.Plan.Untimed}
	}
	if len(state.Queue) > 0 {
		output.Next = &state.Queue[0].Name
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(output)
}
