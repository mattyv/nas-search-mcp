package main

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/mattyv/nas-search-mcp/internal/hunch"
	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type hunchSearchInput struct {
	Scope  string `json:"scope,omitempty"`
	Query  string `json:"query,omitempty" jsonschema:"substring of a key or summary"`
	Limit  int    `json:"limit,omitempty" jsonschema:"default 10, at most 50"`
	Offset int    `json:"offset,omitempty"`
}

type hunchRecallInput struct {
	Scope string `json:"scope,omitempty"`
	Key   string `json:"key"`
}

type hunchHistoryInput struct {
	Scope  string `json:"scope,omitempty"`
	Key    string `json:"key"`
	Limit  int    `json:"limit,omitempty" jsonschema:"default 10, at most 50"`
	Offset int    `json:"offset,omitempty"`
}

type hunchSaveInput struct {
	Scope    string         `json:"scope,omitempty"`
	Key      string         `json:"key" jsonschema:"stable identifier such as project/component"`
	Expected int            `json:"expected" jsonschema:"0 to create, otherwise the version returned by hunch_recall"`
	Summary  string         `json:"summary"`
	Source   string         `json:"source" jsonschema:"where this information came from"`
	Data     map[string]any `json:"data" jsonschema:"component as a JSON object up to 64 KiB"`
	Inputs   map[string]int `json:"inputs,omitempty" jsonschema:"all input keys and exact versions used in this calculation, up to 50"`
}

type hunchObserveInput struct {
	Scope     string `json:"scope,omitempty"`
	Key       string `json:"key"`
	Source    string `json:"source"`
	Event     string `json:"event" jsonschema:"stable batch identifier, reuse on retries"`
	Successes int    `json:"successes" jsonschema:"count of trials in which the event occurred"`
	Failures  int    `json:"failures" jsonschema:"count of trials in which the event did not occur"`
}

type hunchInvestigateInput struct {
	Scope    string `json:"scope,omitempty"`
	Snapshot string `json:"snapshot" jsonschema:"key of a saved open Hunch snapshot with active hypotheses and posterior weights including other"`
	Design   string `json:"design" jsonschema:"key of a saved design with loss by action and hypothesis, and tests with cost and yes probabilities [low, central, high] per hypothesis"`
}

func registerHunchTools(target toolTarget, store memoryapi.Store, roots []string, defaultScope string) {
	read := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
	write := &mcp.ToolAnnotations{DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)}
	tool := func(name, description string, annotations *mcp.ToolAnnotations) *mcp.Tool {
		// Component and plan payloads are raw JSON objects. The default schema generator
		// would treat json.RawMessage as a byte slice.
		return &mcp.Tool{Name: name, Description: description + " Omit scope to use this connection's default scope." + memEvidenceNote, Annotations: annotations,
			OutputSchema: json.RawMessage(`{"type":"object","properties":{"items":{"type":"array","items":{"type":"object"}},"plan":{"type":"object"},"duplicate":{"type":"boolean"}}}`)}
	}
	run := func(ctx context.Context, r memoryapi.HunchRequest) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
		var zero memoryapi.HunchResult
		scope, err := writeScope(r.Scope, defaultScope, roots)
		if err != nil {
			return nil, zero, err
		}
		r.Scope = scope
		result, err := store.Hunch(ctx, roots, r)
		if errors.Is(err, memoryapi.ErrConflict) {
			return nil, zero, errors.New("conflict: use hunch_recall to check current versions and refresh stale inputs before retrying. Reuse a batch identifier only with the original evidence")
		}
		if err != nil {
			return nil, zero, memError(err)
		}
		if r.Op == "investigate" {
			result, err = hunch.Investigate(result)
			if err != nil {
				return nil, zero, memError(err)
			}
		}
		if result.Items == nil {
			result.Items = []memoryapi.HunchItem{}
		}
		return nil, result, nil
	}
	addSharedTool(target, tool("hunch_search", "Find stored reasoning components by key or summary. Check stale before reuse.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchSearchInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "search", Scope: in.Scope, Query: in.Query, Limit: in.Limit, Offset: in.Offset})
		})
	addSharedTool(target, tool("hunch_recall", "Read one component and its input versions. Recompute stale conclusions before relying on them.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchRecallInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "recall", Scope: in.Scope, Key: in.Key})
		})
	addSharedTool(target, tool("hunch_history", "Inspect earlier revisions and sources for a key, newest first.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchHistoryInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "history", Scope: in.Scope, Key: in.Key, Limit: in.Limit, Offset: in.Offset})
		})
	addSharedTool(target, tool("hunch_save", "Save a versioned reasoning component when asked to track a problem. Include every input version for derived conclusions. Previous versions persist. Do not store secrets.", write),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchSaveInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			data, err := json.Marshal(in.Data)
			if err != nil {
				return nil, memoryapi.HunchResult{}, memInvalid("data must be a JSON object")
			}
			return run(ctx, memoryapi.HunchRequest{Op: "save", Scope: in.Scope, Key: in.Key, Expected: in.Expected, Source: in.Source, Summary: in.Summary, Data: data, Inputs: in.Inputs})
		})
	addSharedTool(target, tool("hunch_observe", "Record an independent batch of binary trials for a common rate with a Beta(1,1) prior. Only record actual non-overlapping evidence. Reuse event on retry.", write),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchObserveInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "observe", Scope: in.Scope, Key: in.Key, Source: in.Source, Event: in.Event, Successes: in.Successes, Failures: in.Failures})
		})
	addSharedTool(target, tool("hunch_investigate", "Compare binary experiments using a saved snapshot and design. Returns a plan under the supplied assumptions. No experiment runs.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchInvestigateInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "investigate", Scope: in.Scope, Key: in.Snapshot, Design: in.Design})
		})
}
