package hunch

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

//go:embed testdata/example.json
var sampleSnapshot string

//go:embed testdata/design.json
var sampleDesign string

// Schema describes the two objects to save as component data. The schemas
// cover the wire format. Investigate also checks cross-object constraints.
func Schema() map[string]any {
	number := object{"type": "number", "minimum": 0, "maximum": maxCost}
	prob := object{"type": "number", "minimum": 0, "maximum": 1}
	name := object{"type": "string", "minLength": 1, "maxLength": 160, "description": "Nonblank, at most 160 UTF-8 bytes."}
	bounds := object{"type": "array", "minItems": 3, "maxItems": 3, "items": prob, "description": "[low, central, high] in ascending order for the probability of yes."}
	props := func(p object) object {
		return object{"type": "object", "properties": p, "required": slices.Sorted(maps.Keys(p))}
	}
	table := func(item object) object {
		return object{"type": "object", "propertyNames": name, "minProperties": 1, "maxProperties": 12, "additionalProperties": item}
	}
	row := func(item object) object {
		return object{"type": "object", "required": []string{"other"}, "minProperties": 2, "maxProperties": 8, "additionalProperties": item, "description": "Use exactly the active hypothesis IDs from the snapshot."}
	}
	active := props(object{"id": name, "status": object{"const": "active"}, "posterior": prob})
	snapshotSchema := props(object{"status": object{"const": "open"}, "hypotheses": object{
		"type": "array", "minItems": 2, "contains": active, "minContains": 2, "maxContains": 8,
		"items":       object{"type": "object", "required": []string{"status"}, "properties": object{"status": object{"type": "string", "minLength": 1}}, "if": object{"properties": object{"status": object{"const": "active"}}}, "then": active},
		"description": "Include other. Active IDs must be unique and their posterior values must sum to 1. Use posterior for probabilities. The weight field is ignored.",
	}})
	test := props(object{"cost": number, "yes": row(bounds)})
	designSchema := props(object{"loss": table(row(number)), "tests": table(test)})
	const dialect = "https://json-schema.org/draft/2020-12/schema"
	snapshotSchema["$schema"] = dialect
	designSchema["$schema"] = dialect
	return object{
		"snapshot": snapshotSchema, "design": designSchema,
		"examples":  object{"snapshot": json.RawMessage(sampleSnapshot), "design": json.RawMessage(sampleDesign)},
		"precision": object{"probability": 0.0001, "loss": 0.001, "cost": 0.001},
		"usage":     "Save examples.snapshot and examples.design as separate components. Pass their keys to hunch_investigate as snapshot and design. Use the same units for costs and losses.",
	}
}

// SelfTest runs the embedded fixtures directly through the planner. It has no
// store, external dependencies or write path. The bit counts are diagnostic
// values rounded to three decimal places, never used to rank the experiments.
func SelfTest() (map[string]any, error) {
	in := memoryapi.HunchResult{Items: []memoryapi.HunchItem{
		{Key: "snapshot", Version: 1, Data: json.RawMessage(sampleSnapshot)},
		{Key: "design", Version: 1, Data: json.RawMessage(sampleDesign)},
	}}
	out, err := Investigate(in)
	if err != nil {
		return nil, fmt.Errorf("Hunch example: %w", err)
	}
	var doc struct{ Result json.RawMessage }
	if err = json.Unmarshal(out.Plan, &doc); err != nil {
		return nil, err
	}
	var result struct {
		ActNow                                string
		ExpectedLoss, PerfectInformationValue float64
		RecommendedTest                       string
		Tests                                 []score
	}
	if err = json.Unmarshal(doc.Result, &result); err != nil {
		return nil, err
	}
	if len(result.Tests) != 2 {
		return nil, fmt.Errorf("Hunch example expected two test results")
	}
	vendor, cache := result.Tests[0], result.Tests[1]
	milliValue := func(v float64) int { return int(math.Round(v * 1000)) }
	ok := policy.HunchSelfTest(result.RecommendedTest, milliValue(vendor.Central.Net), milliValue(vendor.Robust.Net),
		milliValue(cache.Central.Net), milliValue(cache.Robust.Net), milliValue(vendor.Bits), milliValue(cache.Bits))
	ok = ok && policy.HunchExampleAction(result.ActNow, milliValue(result.ExpectedLoss), milliValue(result.PerfectInformationValue), cache.Central.IfYes, cache.Central.IfNo)
	return object{
		"ok": ok, "writes": 0, "result": doc.Result,
		"expected": object{
			"actNow": "local triage", "expectedLoss": 11, "perfectInformationValue": 10, "cacheIfYes": "local triage", "cacheIfNo": "local triage",
			"recommendedTest": "Vendor probe fails",
			"tests": []object{
				{"test": "Vendor probe fails", "bits": 0.346, "centralNet": 6.74, "robustNet": 4.225},
				{"test": "Cache replay fails", "bits": 0.780, "centralNet": -1, "robustNet": -1},
			},
		},
		"explanation": "Cache replay gives more information, but both outcomes lead to local triage. Its cost reduces expected value by one unit. The vendor probe can change the action.",
	}, nil
}
