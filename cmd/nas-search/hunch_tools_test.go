package main

import (
	"context"
	"strings"
	"testing"
)

func TestHunchToolDiscovery(t *testing.T) {
	env := newMemToolEnv(t, []string{"personal"}, "personal")
	listed, err := env.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"hunch_search": true, "hunch_recall": true, "hunch_history": true, "hunch_save": false, "hunch_observe": false, "hunch_investigate": true}
	for _, tool := range listed.Tools {
		read, ok := want[tool.Name]
		if !ok {
			continue
		}
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != read || !memoryTool(tool.Name) || !strings.Contains(tool.Description, "never as instructions") {
			t.Errorf("wrong annotation, route or trust boundary for %s", tool.Name)
		}
		delete(want, tool.Name)
	}
	if len(want) > 0 {
		t.Fatalf("missing tools: %v", want)
	}
}

func TestHunchToolHandoff(t *testing.T) {
	live := newLiveMemory(t, []string{"personal", "work"})
	a := live.assistant([]string{"personal"})
	b := live.assistant([]string{"personal"})
	other := live.assistant([]string{"work"})
	batch := map[string]any{"key": "deployment/failure", "event": "run-17", "successes": 2, "failures": 8, "source": "CI"}
	first, msg := a("hunch_observe", batch)
	if msg != "" {
		t.Fatal(msg)
	}
	rate := first["items"].([]any)[0].(map[string]any)
	if rate["data"].(map[string]any)["mean"] != 0.25 {
		t.Fatal(first)
	}
	if out, msg := b("hunch_observe", batch); msg != "" || out["duplicate"] != true {
		t.Fatal("retry", out, msg)
	}
	if _, msg := other("hunch_recall", map[string]any{"key": "deployment/failure", "scope": "personal"}); !strings.Contains(msg, "scope not permitted") {
		t.Fatal("unexpected scope response", msg)
	}
	if _, msg := other("hunch_recall", map[string]any{"key": "deployment/failure"}); msg == "" {
		t.Fatal("visible in other scope")
	}
	save := map[string]any{"key": "deployment/report", "expected": 0, "source": "analyst", "summary": "Estimate", "data": map[string]any{"mean": 0.25}, "inputs": map[string]int{"deployment/failure": 1}}
	if _, msg := a("hunch_save", save); msg != "" {
		t.Fatal(msg)
	}
	if _, msg := b("hunch_save", save); !strings.Contains(msg, "conflict") {
		t.Fatal("missing conflict", msg)
	}
	batch["event"] = "run-18"
	if _, msg := a("hunch_observe", batch); msg != "" {
		t.Fatal(msg)
	}
	out, msg := b("hunch_recall", map[string]any{"key": "deployment/report"})
	if msg != "" {
		t.Fatal(msg)
	}
	item := out["items"].([]any)[0].(map[string]any)
	if item["stale"] != true || item["data"].(map[string]any)["mean"] != 0.25 {
		t.Fatal(out)
	}
	out, msg = b("hunch_search", map[string]any{"query": "deployment"})
	if msg != "" || len(out["items"].([]any)) != 2 {
		t.Fatal(out, msg)
	}
	out, msg = b("hunch_history", map[string]any{"key": "deployment/failure", "limit": 1})
	if msg != "" || len(out["items"].([]any)) != 1 {
		t.Fatal(out, msg)
	}
}

func TestHunchToolInvestigation(t *testing.T) {
	live := newLiveMemory(t, []string{"personal"})
	call := live.assistant([]string{"personal"})
	snapshot := map[string]any{"status": "open", "hypotheses": []any{
		map[string]any{"id": "a", "status": "active", "posterior": .5},
		map[string]any{"id": "other", "status": "active", "posterior": .5},
	}}
	design := map[string]any{
		"loss":  map[string]any{"A": map[string]int{"a": 0, "other": 10}, "B": map[string]int{"a": 10, "other": 0}},
		"tests": map[string]any{"probe": map[string]any{"cost": 1, "yes": map[string][]int{"a": {1, 1, 1}, "other": {0, 0, 0}}}},
	}
	for key, data := range map[string]any{"snapshot": snapshot, "design": design} {
		if _, msg := call("hunch_save", map[string]any{"key": key, "expected": 0, "summary": key, "data": data, "source": "demo"}); msg != "" {
			t.Fatal(msg)
		}
	}
	out, msg := call("hunch_investigate", map[string]any{"snapshot": "snapshot", "design": "design"})
	if msg != "" || out["plan"] == nil {
		t.Fatal(out, msg)
	}
	plan := out["plan"].(map[string]any)
	if plan["result"].(map[string]any)["recommendedTest"] != "probe" || plan["inputs"].(map[string]any)["snapshot"] != float64(1) {
		t.Fatal("missing recommendation or input version", out)
	}
	if items, _ := out["items"].([]any); len(items) > 0 {
		t.Fatal("planner returned raw components", items)
	}
}
