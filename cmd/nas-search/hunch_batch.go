package main

import (
	"encoding/json"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

type hunchBatchInput struct {
	Scope      string           `json:"scope,omitempty"`
	Operations []hunchOperation `json:"operations" jsonschema:"1 to 12 save or observe operations executed in order in one scope"`
}

// Use pointers to distinguish omitted counts and versions from explicit zero.
// Scope and nested batches are deliberately absent from the item schema.
type hunchOperation struct {
	Op        string         `json:"op" jsonschema:"save or observe"`
	Key       string         `json:"key"`
	Source    string         `json:"source"`
	Expected  *int           `json:"expected,omitempty" jsonschema:"save requires 0 to create or the current version to update"`
	Summary   string         `json:"summary,omitempty" jsonschema:"required for save"`
	Data      map[string]any `json:"data,omitempty" jsonschema:"save requires a JSON object"`
	Inputs    map[string]int `json:"inputs,omitempty" jsonschema:"save only, maps keys to exact input versions"`
	Event     string         `json:"event,omitempty" jsonschema:"observe requires a stable batch identifier"`
	Successes *int           `json:"successes,omitempty" jsonschema:"observe requires the count of trials in which the event occurred"`
	Failures  *int           `json:"failures,omitempty" jsonschema:"observe requires the count of trials in which the event did not occur"`
}

func (in hunchBatchInput) request() (memoryapi.HunchRequest, error) {
	r := memoryapi.HunchRequest{Op: "batch", Scope: in.Scope}
	if !policy.HunchBatchSize(len(in.Operations)) {
		return r, memInvalid("operations must contain 1 to 12 entries")
	}
	for i, op := range in.Operations {
		if !policy.HunchBatchOp(op.Op) {
			return r, memInvalid("operations[%d].op must be save or observe", i)
		}
		item := memoryapi.HunchRequest{Op: op.Op, Key: op.Key, Source: op.Source}
		switch op.Op {
		case "save":
			if op.Expected == nil || op.Summary == "" || op.Data == nil {
				return r, memInvalid("operations[%d] save requires expected, summary and data", i)
			}
			if op.Event != "" || op.Successes != nil || op.Failures != nil {
				return r, memInvalid("operations[%d] save cannot include event, successes or failures", i)
			}
			data, err := json.Marshal(op.Data)
			if err != nil {
				return r, memInvalid("operations[%d].data must be a JSON object", i)
			}
			item.Expected, item.Summary, item.Data, item.Inputs = *op.Expected, op.Summary, data, op.Inputs
		case "observe":
			if op.Event == "" || op.Successes == nil || op.Failures == nil {
				return r, memInvalid("operations[%d] observe requires event, successes and failures", i)
			}
			if op.Expected != nil || op.Summary != "" || op.Data != nil || op.Inputs != nil {
				return r, memInvalid("operations[%d] observe cannot include expected, summary, data or inputs", i)
			}
			item.Event, item.Successes, item.Failures = op.Event, *op.Successes, *op.Failures
		}
		r.Batch = append(r.Batch, item)
	}
	return r, nil
}
