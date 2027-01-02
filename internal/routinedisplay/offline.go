package routinedisplay

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const OfflinePath = "/v1/offline"
const maxOfflineBytes = 2 << 20

type OfflineReader interface {
	Offline(context.Context) (routine.OfflineWeek, error)
}

// Offline serves enrolled tablets or the disposable preview.
// Both routes must share one instance ID for the lifetime of the database.
func Offline(store OfflineReader, token, instance string) http.Handler {
	expected := sha256.Sum256([]byte("Bearer " + token))
	enabled := token != "" && instance != ""
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch {
		case !enabled || r.URL.Path != OfflinePath:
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
			writeOffline(w, r, store, instance)
		}
	})
}

type offlineResponse struct {
	display
	Instance     string        `json:"instance"`
	PlanRevision int64         `json:"planRevision"`
	Until        int64         `json:"untilMs"`
	Slots        []offlineSlot `json:"slots"`
}

type offlineSlot struct {
	Name    string `json:"name"`
	Start   int64  `json:"startMs"`
	End     int64  `json:"endsMs"`
	Untimed bool   `json:"untimed,omitempty"`
}

func writeOffline(w http.ResponseWriter, r *http.Request, store OfflineReader, instance string) {
	week, err := store.Offline(r.Context())
	if err != nil {
		http.Error(w, "Clock unavailable.", http.StatusServiceUnavailable)
		return
	}

	// Check the encoded byte count before writing any part of a cache update.
	body, err := json.Marshal(offlineView(week, instance))
	if err != nil || len(body) > maxOfflineBytes {
		http.Error(w, "Offline schedule unavailable.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

// Copy only the child-facing fields of the same transaction's live state.
func offlineView(week routine.OfflineWeek, instance string) offlineResponse {
	state := week.State
	response := offlineResponse{
		display:  display{Version: 1, Revision: state.Revision, Now: state.Now},
		Instance: instance, PlanRevision: week.PlanRevision, Until: week.Until,
		Slots: make([]offlineSlot, len(week.Slots)),
	}
	if current := state.Current; current != nil {
		response.Current = &activity{Name: current.Plan.Name, Ends: current.Ends, Untimed: current.Plan.Untimed}
	}
	if len(state.Queue) > 0 {
		response.Next = &state.Queue[0].Name
	}
	for i, s := range week.Slots {
		response.Slots[i] = offlineSlot{Name: s.Name, Start: s.Start, End: s.End, Untimed: s.Untimed}
	}
	return response
}
