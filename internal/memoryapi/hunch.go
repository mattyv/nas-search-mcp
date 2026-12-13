package memoryapi

import (
	"context"
	"encoding/json"
	"time"
)

// HunchRequest addresses one exact scope. Op is fixed by the MCP tool.
type HunchRequest struct {
	Verified  bool            `json:"verified,omitempty"`
	StaleOnly bool            `json:"stale_only,omitempty"`
	Batch     []HunchRequest  `json:"batch,omitempty"`
	Op        string          `json:"op,omitempty"`
	Scope     string          `json:"scope,omitempty"`
	Key       string          `json:"key,omitempty"`
	Query     string          `json:"query,omitempty"`
	Summary   string          `json:"summary,omitempty"`
	Source    string          `json:"source,omitempty"`
	Event     string          `json:"event,omitempty"`
	Design    string          `json:"design,omitempty"`
	Expected  int             `json:"expected,omitempty"`
	Limit     int             `json:"limit,omitempty"`
	Offset    int             `json:"offset,omitempty"`
	Successes int             `json:"successes,omitempty"`
	Failures  int             `json:"failures,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	Inputs    map[string]int  `json:"inputs,omitempty"`
}

type HunchResult struct {
	Dependents []string        `json:"dependents,omitempty"`
	More       bool            `json:"more,omitempty"`
	Items      []HunchItem     `json:"items"`
	Plan       json.RawMessage `json:"plan,omitempty"`
	Duplicate  bool            `json:"duplicate,omitempty"`
}

type HunchItem struct {
	Origin    string          `json:"origin,omitempty"`
	ExpiresAt *time.Time      `json:"expires_at,omitempty"`
	Key       string          `json:"key,omitempty"`
	Summary   string          `json:"summary,omitempty"`
	Source    string          `json:"source,omitempty"`
	Event     string          `json:"event,omitempty"`
	Kind      string          `json:"kind,omitempty"`
	Version   int             `json:"version"`
	Successes int             `json:"successes,omitempty"`
	Failures  int             `json:"failures,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	Inputs    map[string]int  `json:"inputs,omitempty"`
	Stale     bool            `json:"stale"`
	UpdatedAt time.Time       `json:"updated_at,omitempty"`
}

func (c *Client) Hunch(ctx context.Context, roots []string, r HunchRequest) (HunchResult, error) {
	var out HunchResult
	err := c.call(ctx, roots, "Hunch", r, &out)
	return out, err
}
