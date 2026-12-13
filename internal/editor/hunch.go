package editor

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/mattyv/nas-search-mcp/internal/hunch"
	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

func (s *server) hunchPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, 200, "hunch", page{Title: "Hunch", Nav: "hunch", Data: map[string]any{"Scope": s.cfg.DefaultScope, "Roots": s.roots}})
}

// Only these fields cross the owner UI boundary. The handler selects the
// operation, so no JSON field can turn a preview into a write.
type hunchForm struct {
	Scope, Key, Query, Summary, Source, Confirm, DesignKey string
	Expected, Offset                                       int
	Verified                                               bool
	StaleOnly                                              bool `json:"stale_only"`
	Inputs                                                 map[string]int
	Data, Snapshot, Design                                 json.RawMessage
}

func (s *server) hunchAction(w http.ResponseWriter, r *http.Request) {
	// The existing component editor sends JSON. Only the approval page
	// posts a form containing an opaque request and typed confirmation.
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); r.PathValue("action") == "delete" && media == "application/x-www-form-urlencoded" {
		s.hunchDeleteApproval(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fail := func(code int, msg string) {
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	var f hunchForm
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&f) != nil || d.Decode(new(any)) != io.EOF {
		fail(400, "Check the JSON fields and size of your request.")
		return
	}
	if f.Scope == "" {
		f.Scope = s.cfg.DefaultScope
	}
	req := memoryapi.HunchRequest{Op: r.PathValue("action"), Scope: f.Scope, Key: f.Key, Offset: f.Offset}
	var out any
	var err error
	switch req.Op {
	case "search", "detail", "edit", "delete":
		if req.Op == "delete" && !policy.HunchConfirm(f.Key, f.Confirm) {
			fail(400, "Enter the exact key to confirm deletion.")
			return
		}
		req.Query, req.StaleOnly, req.Limit = f.Query, f.StaleOnly, 10
		req.Expected, req.Verified = f.Expected, f.Verified
		req.Summary, req.Source, req.Data, req.Inputs = f.Summary, f.Source, f.Data, f.Inputs
		out, err = s.store.Hunch(r.Context(), s.roots, req)
	case "investigate":
		req.Design = f.DesignKey
		var pair, plan memoryapi.HunchResult
		pair, err = s.store.Hunch(r.Context(), s.roots, req)
		if err == nil {
			plan, err = hunch.Investigate(pair)
			if err == nil {
				out = map[string]any{"plan": plan.Plan, "snapshot": pair.Items[0].Data, "design": pair.Items[1].Data}
			}
		}
	case "simulate":
		// Deliberately no store access or real version claims in simulations.
		var simulated memoryapi.HunchResult
		simulated, err = hunch.Investigate(memoryapi.HunchResult{Items: []memoryapi.HunchItem{
			{Key: "snapshot", Data: f.Snapshot}, {Key: "design", Data: f.Design},
		}})
		if err == nil {
			var view struct {
				Result json.RawMessage `json:"result"`
			}
			err = json.Unmarshal(simulated.Plan, &view)
			out = view
		}
	case "schema":
		out = hunch.Schema()
	case "self-test":
		out, err = hunch.SelfTest()
	default:
		fail(404, "Unknown action.")
		return
	}
	switch {
	case err == nil:
		json.NewEncoder(w).Encode(out)
	case errors.Is(err, memoryapi.ErrScope):
		fail(403, "This scope is unavailable.")
	case errors.Is(err, memoryapi.ErrConflict):
		fail(409, "A version changed, an input is stale or a dependent still uses this key. Refresh and check the links.")
	case errors.Is(err, memoryapi.ErrNotFound):
		fail(404, "Check the key and scope. Temporary records may have expired.")
	case errors.Is(err, memoryapi.ErrInvalid):
		fail(400, strings.TrimPrefix(err.Error(), "invalid request: "))
	default:
		fail(500, "Hunch could not complete this request.")
	}
}
