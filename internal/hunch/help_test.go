package hunch

import (
	"encoding/json"
	"testing"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func TestSchemaExamplesRoundTrip(t *testing.T) {
	data, err := json.Marshal(Schema())
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Examples         map[string]json.RawMessage
		Snapshot, Design map[string]any
	}
	if err = json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	if schema.Snapshot["type"] != "object" || schema.Design["type"] != "object" {
		t.Fatalf("missing schemas: %s", data)
	}
	var in memoryapi.HunchResult
	for _, key := range []string{"snapshot", "design"} {
		in.Items = append(in.Items, memoryapi.HunchItem{Key: key, Data: schema.Examples[key], Version: 1})
	}
	if _, err := Investigate(in); err != nil {
		t.Fatal(err)
	}
}

func TestSelfTest(t *testing.T) {
	report, err := SelfTest()
	if err != nil {
		t.Fatal(err)
	}
	if report["ok"] != true || report["writes"] != 0 || report["expected"] == nil {
		t.Fatalf("self-test failure: %+v", report)
	}
	data, err := json.Marshal(report["result"])
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		RecommendedTest string
		Tests           []score
	}
	if err = json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	expected := report["expected"].(object)
	if expected["actNow"] != "local triage" || expected["expectedLoss"] != 11 || expected["perfectInformationValue"] != 10 {
		t.Fatal("missing action and loss checks")
	}
	if result.RecommendedTest != "Vendor probe fails" || len(result.Tests) != 2 {
		t.Fatal(string(data))
	}
	vendor, cache := result.Tests[0], result.Tests[1]
	if vendor.Bits < .3455 || vendor.Bits >= .3465 || cache.Bits < .7795 || cache.Bits >= .7805 || cache.Robust.Net != -1 || vendor.Robust.Net != 4.225 {
		t.Fatal(string(data))
	}
}
