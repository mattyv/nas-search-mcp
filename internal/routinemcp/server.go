// Package routinemcp serves only the disposable loopback clock preview.
package routinemcp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const Path = "/mcp"
const maxBody = 32 << 10
const actor = "MCP preview"

func Demo(store *routine.Store, token string) http.Handler {
	if len(token) < 32 {
		return http.NotFoundHandler()
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "routine-clock-demo", Version: "1"}, nil)
	registerTimers(server, store)
	registerPlanner(server, store, actor)
	registerCalendar(server, store)

	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !authorized(r, token) {
			http.Error(w, "Clock demo credential required", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		if r.ContentLength > maxBody {
			http.Error(w, "Request too large", 413)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		transport.ServeHTTP(w, r)
	})
}

func authorized(r *http.Request, token string) bool {
	return len(r.Header.Values("Tailscale-Funnel-Request")) == 0 && len(r.Header.Values("Origin")) == 0 && r.URL.RawQuery == "" &&
		len(r.Header.Values("Authorization")) == 1 &&
		hmac.Equal([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token))
}

type timerInput struct {
	ID           string `json:"id" jsonschema:"Unique command ID. Reuse only for confirmation or an identical retry."`
	Revision     int64  `json:"revision" jsonschema:"Live revision from routine_state."`
	Name         string `json:"name" jsonschema:"Activity name up to 48 characters."`
	Minutes      int64  `json:"minutes,omitempty" jsonschema:"Duration from 1 to 1440 minutes. Supply either minutes or deadline_ms."`
	Deadline     int64  `json:"deadline_ms,omitempty" jsonschema:"Absolute future Unix timestamp in milliseconds instead of minutes."`
	Choice       string `json:"choice" jsonschema:"Always start with start. Only after the parent chooses, send replace or queue."`
	Confirmation string `json:"confirmation,omitempty" jsonschema:"Use the confirmation returned by a conflict, keeping the same ID, revision and plan."`
}

type timerReply struct {
	Status           string        `json:"status"`
	State            routine.State `json:"state"`
	AppliedRevision  int64         `json:"appliedRevision,omitempty"`
	RemainingMinutes uint64        `json:"remainingMinutes"`
	Confirmation     string        `json:"confirmation,omitempty"`
}

type timers struct {
	store *routine.Store
	key   []byte
}

func registerTimers(server *mcp.Server, store *routine.Store) {
	t := timers{store: store, key: []byte(rand.Text())}
	mcp.AddTool(server, &mcp.Tool{Name: "routine_state", Description: "Read the live revision, activity, initiator, remaining minutes and queue. Times are Unix milliseconds.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, t.read)
	mcp.AddTool(server, &mcp.Tool{Name: "routine_timer", Description: "Request a timer with start. On conflict show the current activity, initiator, start, deadline and remaining minutes. Ask whether to keep, replace or queue. Keep needs no call. Never retry stale changes without fresh review."}, t.write)
}

func (t timers) read(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, timerReply, error) {
	state, err := t.store.Snapshot(ctx)
	return reply(routine.Result{State: state, Status: "ok"}, err)
}

func (t timers) write(ctx context.Context, _ *mcp.CallToolRequest, in timerInput) (*mcp.CallToolResult, timerReply, error) {
	cmd, ok := in.command()
	if !ok {
		return nil, timerReply{Status: "invalid"}, nil
	}
	if !t.reviewed(cmd, in.Confirmation) {
		return nil, timerReply{Status: "review_required"}, nil
	}
	result, err := t.store.Apply(ctx, cmd)
	response, out, err := reply(result, err)
	if out.Status == "conflict" {
		out.Confirmation = t.ticket(cmd)
	}
	return response, out, err
}

func reply(r routine.Result, err error) (*mcp.CallToolResult, timerReply, error) {
	if err != nil {
		return nil, timerReply{}, errors.New("clock unavailable")
	}
	out := timerReply{Status: r.Status, State: r.State, AppliedRevision: r.AppliedRevision}
	if r.State.Current != nil {
		_, out.RemainingMinutes = policy.Countdown(r.State.Now, r.State.Current.Ends)
	}
	return nil, out, nil
}

func (in timerInput) command() (routine.Command, bool) {
	plan := routine.Plan{Name: in.Name, Deadline: in.Deadline}
	if in.Minutes != 0 {
		if !policy.RoutineMinutes(in.Minutes) || in.Deadline != 0 {
			return routine.Command{}, false
		}
		plan.Duration = in.Minutes * time.Minute.Milliseconds()
	} else if in.Deadline <= 0 {
		return routine.Command{}, false
	}
	return routine.Command{ID: in.ID, Device: "clock-mcp", Actor: actor, Expected: in.Revision, Choice: in.Choice, Plan: plan}, true
}

// Only the decision may change after the initial conflict. A fresh demo
// generates its own signing key. The journal rechecks the revision on commit.
func (t timers) ticket(cmd routine.Command) string {
	cmd.Choice = "start"
	data, _ := json.Marshal(cmd)
	mac := hmac.New(sha256.New, t.key)
	mac.Write(data)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func (t timers) reviewed(cmd routine.Command, confirmation string) bool {
	switch cmd.Choice {
	case "replace", "queue":
		return hmac.Equal([]byte(confirmation), []byte(t.ticket(cmd)))
	default:
		return true
	}
}
