// Package routinecommand serves tablet commands and parent review.
// Only the disposable loopback preview accepts a public test credential.
package routinecommand

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const (
	Commands             = "/v1/commands"
	Review               = "/v1/review"
	previewAuthorization = "Bearer local-command-preview-only"
)

type preview struct{ *tablet }

type tablet struct {
	expected [sha256.Size]byte
	device   string
	store    *routine.Store
	instance string
}

// New is restricted to disposable loopback previews.
func New(store *routine.Store) *preview {
	return &preview{&tablet{
		store: store, instance: rand.Text(), device: "preview-tablet",
		expected: sha256.Sum256([]byte(previewAuthorization)),
	}}
}

// NewTablet binds requests to a configured device and a persistent store identity.
// Missing or invalid configuration disables both routes.
func NewTablet(store *routine.Store, token, instance, device string) http.Handler {
	if store == nil || !validTabletConfig(token, instance, device) {
		return &tablet{}
	}
	return &tablet{store: store, instance: instance, device: device, expected: sha256.Sum256([]byte("Bearer " + token))}
}

func validTabletConfig(token, instance, device string) bool {
	if len(token) < 32 || "Bearer "+token == previewAuthorization || strings.ContainsAny(token, " \t\r\n\x00") {
		return false
	}
	if len(instance) < 26 || !validIdentity(instance) {
		return false
	}
	return len(device) <= 128 && validIdentity(device)
}

func validIdentity(value string) bool {
	return value != "" && strings.TrimSpace(value) == value && utf8.ValidString(value) && !strings.ContainsAny(value, "\x00\r\n")
}

// Instance identifies this temporary database across command and offline reads.
func (p *preview) Instance() string { return p.instance }

func (p *tablet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if p.store == nil {
		http.NotFound(w, r)
		return
	}
	if len(r.Header.Values("Tailscale-Funnel-Request")) != 0 || len(r.Header.Values("Origin")) != 0 {
		http.Error(w, "Local tablet only.", http.StatusForbidden)
		return
	}
	if !authorized(r, p.expected) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "Tablet command credential required.", http.StatusUnauthorized)
		return
	}
	switch r.URL.Path {
	case Commands:
		if requireMethod(w, r, http.MethodPost) {
			p.submit(w, r)
		}
	case Review:
		if requireMethod(w, r, http.MethodGet) {
			p.review(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func (p *tablet) submit(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if len(r.Header.Values("Content-Type")) != 1 || err != nil || media != "application/json" {
		http.Error(w, "Expected JSON.", http.StatusUnsupportedMediaType)
		return
	}
	cmd, instance, ok := decode(http.MaxBytesReader(w, r.Body, 4096))
	if !ok {
		http.Error(w, "Invalid command format.", http.StatusBadRequest)
		return
	}
	if instance != p.instance {
		http.Error(w, "Clock changed. Refresh before trying again.", http.StatusConflict)
		return
	}
	cmd.Device = p.device
	result, err := p.store.Apply(r.Context(), cmd)
	if err != nil {
		http.Error(w, "Clock unavailable.", http.StatusServiceUnavailable)
		return
	}
	send(w, receipt{Version: 1, Status: result.Status, AppliedRevision: result.AppliedRevision})
}

func (p *tablet) review(w http.ResponseWriter, r *http.Request) {
	state, err := p.store.Snapshot(r.Context())
	if err != nil {
		http.Error(w, "Clock unavailable.", http.StatusServiceUnavailable)
		return
	}
	reply := reviewState{Version: 1, Instance: p.instance, Revision: state.Revision, Now: state.Now}
	if current := state.Current; current != nil {
		reply.Current = &activity{Name: current.Plan.Name, Actor: current.Actor, Started: current.Started, Ends: current.Ends, Untimed: current.Plan.Untimed}
	}
	send(w, reply)
}

type receipt struct {
	Version         int    `json:"version"`
	Status          string `json:"status"`
	AppliedRevision int64  `json:"appliedRevision"`
}
type reviewState struct {
	Version  int       `json:"version"`
	Instance string    `json:"instance"`
	Revision int64     `json:"revision"`
	Now      int64     `json:"nowMs"`
	Current  *activity `json:"current"`
}
type activity struct {
	Name    string `json:"name"`
	Actor   string `json:"actor"`
	Started int64  `json:"startedMs"`
	Ends    int64  `json:"endsMs"`
	Untimed bool   `json:"untimed,omitempty"`
}

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	http.Error(w, "Unsupported method.", http.StatusMethodNotAllowed)
	return false
}

func authorized(r *http.Request, expected [sha256.Size]byte) bool {
	if len(r.Header.Values("Authorization")) != 1 {
		return false
	}
	provided := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	return subtle.ConstantTimeCompare(provided[:], expected[:]) == 1
}
