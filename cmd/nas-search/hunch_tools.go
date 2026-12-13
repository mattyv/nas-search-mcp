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

const hunchScratchNote = " Use new scratch/ keys for temporary examples without dependency links. Check expires_at for expiry 24 hours after the last write."

func registerHunchTools(server *mcp.Server, store memoryapi.Store, roots []string, defaultScope string) {
	read := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: boolPtr(false)}
	write := &mcp.ToolAnnotations{DestructiveHint: boolPtr(false), OpenWorldHint: boolPtr(false)}
	tool := func(name, description string, annotations *mcp.ToolAnnotations) *mcp.Tool {
		// Component and plan payloads are raw JSON objects. The default schema generator
		// would treat json.RawMessage as a byte slice.
		return &mcp.Tool{Name: name, Description: description + " Omit scope to use this connection's default scope." + memEvidenceNote, Annotations: annotations,
			OutputSchema: json.RawMessage(`{"type":"object","properties":{"items":{"type":"array","items":{"type":"object"}},"plan":{"type":"object"},"duplicate":{"type":"boolean"},"more":{"type":"boolean"}}}`)}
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
	mcp.AddTool(server, &mcp.Tool{Name: "hunch_schema", Annotations: read, Description: "Get the snapshot and experiment design JSON schemas and working examples for hunch_investigate. Use these before saving a new model. Reads no stored data." + memEvidenceNote},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, map[string]any, error) {
			return nil, hunch.Schema(), nil
		})
	mcp.AddTool(server, &mcp.Tool{Name: "hunch_self_test", Annotations: read, Description: "Check the Hunch planner against a built-in example without reading or writing any saved evidence. Returns expected and calculated results." + memEvidenceNote},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, map[string]any, error) {
			report, err := hunch.SelfTest()
			if err != nil {
				return nil, nil, errors.New("Hunch planner self-test failed. Check the service version before relying on recommendations")
			}
			return nil, report, nil
		})
	mcp.AddTool(server, tool("hunch_batch", "Apply 1 to 12 save or observe operations in order. All succeed together or none are saved. Set scope once for the whole batch. Use hunch_schema for snapshot and design examples. Returns items in request order."+hunchScratchNote, write),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchBatchInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			r, err := in.request()
			if err != nil {
				return nil, memoryapi.HunchResult{}, err
			}
			return run(ctx, r)
		})
	mcp.AddTool(server, tool("hunch_search", "Find keys, summaries and versions without loading component data. Call hunch_recall for details. Check stale before reuse.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchSearchInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "search", Scope: in.Scope, Query: in.Query, Limit: in.Limit, Offset: in.Offset})
		})
	mcp.AddTool(server, tool("hunch_recall", "Read one component, its source and exact input versions. Recompute stale conclusions before relying on them. Use the returned version as expected when updating.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchRecallInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "recall", Scope: in.Scope, Key: in.Key})
		})
	mcp.AddTool(server, tool("hunch_history", "Inspect revision metadata, source and input versions for one key, newest first. Use offset for the next page.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchHistoryInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "history", Scope: in.Scope, Key: in.Key, Limit: in.Limit, Offset: in.Offset})
		})
	mcp.AddTool(server, tool("hunch_save", "Save one versioned JSON component. Call hunch_schema for snapshot and design examples. Include all input versions for derived conclusions. Previous versions persist. Do not store secrets."+hunchScratchNote, write),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchSaveInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			data, err := json.Marshal(in.Data)
			if err != nil {
				return nil, memoryapi.HunchResult{}, memInvalid("data must be a JSON object")
			}
			return run(ctx, memoryapi.HunchRequest{Op: "save", Scope: in.Scope, Key: in.Key, Expected: in.Expected, Source: in.Source, Summary: in.Summary, Data: data, Inputs: in.Inputs})
		})
	mcp.AddTool(server, tool("hunch_observe", "Update a rate from independent binary trials with a Beta(1,1) prior. Count only actual, non-overlapping trials. Retry with the same event ID, counts and source to avoid double counting."+hunchScratchNote, write),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchObserveInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "observe", Scope: in.Scope, Key: in.Key, Source: in.Source, Event: in.Event, Successes: in.Successes, Failures: in.Failures})
		})
	mcp.AddTool(server, tool("hunch_investigate", "Rank binary tests by worst-case expected benefit after costs. Pass two saved keys, snapshot and design. Call hunch_schema for their formats. A null recommendation means act now under these assumptions. No experiment runs.", read),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchInvestigateInput) (*mcp.CallToolResult, memoryapi.HunchResult, error) {
			return run(ctx, memoryapi.HunchRequest{Op: "investigate", Scope: in.Scope, Key: in.Snapshot, Design: in.Design})
		})
}
