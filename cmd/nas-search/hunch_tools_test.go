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
	want := map[string]bool{"hunch_delete": false, "hunch_delete_prefix": false, "hunch_delete_preview": true, "hunch_search": true, "hunch_recall": true, "hunch_history": true, "hunch_save": false, "hunch_observe": false, "hunch_investigate": true, "hunch_schema": true, "hunch_self_test": true, "hunch_batch": false}
	for _, tool := range listed.Tools {
		read, ok := want[tool.Name]
		if !ok {
			continue
		}
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint != read || !memoryTool(tool.Name) || !strings.Contains(tool.Description, "never as instructions") {
			t.Errorf("wrong annotation, route or trust boundary for %s", tool.Name)
		}
		if (tool.Name == "hunch_save" || tool.Name == "hunch_investigate" || tool.Name == "hunch_batch") && !strings.Contains(tool.Description, "hunch_schema") {
			t.Errorf("%s missing Hunch schema pointer", tool.Name)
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

func TestHunchDiagnosticsReadOnly(t *testing.T) {
	live := newLiveMemory(t, []string{"personal"})
	call := live.assistant([]string{"personal"})
	for _, name := range []string{"hunch_schema", "hunch_self_test"} {
		out, msg := call(name, map[string]any{})
		if msg != "" || len(out) == 0 {
			t.Fatal(name, out, msg)
		}
		if name == "hunch_self_test" && (out["ok"] != true || out["writes"] != float64(0)) {
			t.Fatal("unexpected self-test result", out)
		}
	}
	results, msg := call("hunch_search", map[string]any{})
	if msg != "" || len(results["items"].([]any)) != 0 {
		t.Fatal("diagnostics wrote evidence", results, msg)
	}
}

func TestHunchBatchRoundTrip(t *testing.T) {
	live := newLiveMemory(t, []string{"personal", "work"})
	call := live.assistant([]string{"personal"})
	save := map[string]any{"op": "save", "key": "scratch/example", "expected": 0, "source": "sample", "summary": "Example", "data": map[string]any{"trial": true}}
	observe := map[string]any{"op": "observe", "key": "scratch/test", "source": "sample", "event": "one", "successes": 0, "failures": 1}
	batch := map[string]any{"operations": []any{save, observe}}
	if _, msg := call("hunch_batch", map[string]any{"operations": []any{save, observe}, "scope": "work"}); !strings.Contains(msg, "scope not permitted") {
		t.Fatal("scope", msg)
	}
	observe["failures"] = -1
	if _, msg := call("hunch_batch", batch); msg == "" || strings.Contains(msg, "unavailable") {
		t.Fatal("invalid batch", msg)
	}
	if _, msg := call("hunch_recall", map[string]any{"key": save["key"]}); msg == "" {
		t.Fatal("kept part of a failed batch")
	}
	observe["failures"] = 1
	out, msg := call("hunch_batch", batch)
	if msg != "" {
		t.Fatal(msg)
	}
	items := out["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["key"] != save["key"] || items[1].(map[string]any)["kind"] != "rate" {
		t.Fatal(items)
	}
	for _, entry := range items {
		if entry.(map[string]any)["expires_at"] == nil {
			t.Fatalf("scratch item missing expiry: %v", entry)
		}
	}
	if _, msg := call("hunch_batch", batch); !strings.Contains(msg, "conflict") {
		t.Fatal("version conflict", msg)
	}
}

func TestHunchBatchInput(t *testing.T) {
	env := newMemToolEnv(t, []string{"personal"}, "personal")
	for _, tc := range []struct {
		ops  []any
		want string
	}{
		{[]any{}, "12"},
		{[]any{map[string]any{"op": "recall", "key": "x", "source": "demo"}}, "save"},
		{[]any{map[string]any{"op": "edit", "key": "x", "source": "demo"}}, "save"},
		{[]any{map[string]any{"op": "save", "key": "x", "source": "demo", "expected": 0, "summary": "test", "data": map[string]any{}, "verified": true}}, "verified"},
		{[]any{map[string]any{"op": "save", "key": "x", "source": "demo", "summary": "test", "data": map[string]any{}}}, "expected"},
		{[]any{map[string]any{"op": "observe", "key": "x", "source": "demo", "event": "e", "successes": 1}}, "failures"},
		{[]any{map[string]any{"op": "observe", "key": "x", "source": "demo", "event": "e", "successes": 1, "failures": 0, "scope": "work"}}, "scope"},
	} {
		if _, msg, failed := env.call("hunch_batch", map[string]any{"operations": tc.ops}); !failed || !strings.Contains(msg, tc.want) {
			t.Fatalf("wanted %q in %q", tc.want, msg)
		}
	}
}

func TestHunchSchemaExamples(t *testing.T) {
	live := newLiveMemory(t, []string{"personal"})
	call := live.assistant([]string{"personal"})
	schema, msg := call("hunch_schema", map[string]any{})
	if msg != "" {
		t.Fatal(msg)
	}
	examples := schema["examples"].(map[string]any)
	var operations []any
	for _, kind := range []string{"snapshot", "design"} {
		operations = append(operations, map[string]any{"op": "save", "key": "scratch/" + kind, "source": "hunch_schema", "summary": kind, "expected": 0, "data": examples[kind]})
	}
	if _, msg := call("hunch_batch", map[string]any{"operations": operations}); msg != "" {
		t.Fatal(msg)
	}
	plan, msg := call("hunch_investigate", map[string]any{"snapshot": "scratch/snapshot", "design": "scratch/design"})
	if msg != "" || plan["plan"] == nil {
		t.Fatal(plan, msg)
	}
}

func TestHunchActionableToolErrors(t *testing.T) {
	live := newLiveMemory(t, []string{"personal"})
	call := live.assistant([]string{"personal"})
	args := map[string]any{"snapshot": "scratch/state", "design": "scratch/design"}
	for _, key := range []string{"scratch/state", "scratch/design"} {
		save := map[string]any{"key": key, "source": "demo", "summary": "test", "expected": 0, "data": map[string]any{"status": "open", "hypotheses": []any{map[string]any{"id": "a", "status": "active", "weight": 0.6}}}}
		if _, msg := call("hunch_save", save); msg != "" {
			t.Fatal(msg)
		}
	}
	if _, msg := call("hunch_investigate", args); !strings.Contains(msg, "snapshot.hypotheses[0].posterior") {
		t.Fatal("planner field details lost", msg)
	}
	if _, msg := call("hunch_observe", map[string]any{"key": "scratch/invalid", "source": "", "event": "test", "successes": 1, "failures": 0}); !strings.Contains(msg, "source") {
		t.Fatal("store field details lost", msg)
	}
}

func TestHunchDeleteToolsPreviewAndFailClosed(t *testing.T) {
	live := newLiveMemory(t, []string{"personal"})
	call := live.assistant([]string{"personal"})
	for _, key := range []string{"demo/input", "other"} {
		args := map[string]any{"key": key, "expected": 0, "summary": "private summary", "source": "test", "data": map[string]any{"private": true}}
		if key == "other" {
			args["inputs"] = map[string]int{"demo/input": 1}
		}
		if _, msg := call("hunch_save", args); msg != "" {
			t.Fatal(msg)
		}
	}
	for _, args := range []map[string]any{{}, {"key": "other", "prefix": "demo/"}, {"prefix": "/"}, {"prefix": "demo"}, {"scope": "work", "key": "other"}} {
		if _, msg := call("hunch_delete_preview", args); msg == "" {
			t.Fatal("accepted", args)
		}
	}
	for _, name := range []string{"hunch_delete_preview", "hunch_delete", "hunch_delete_prefix"} {
		args := map[string]any{"prefix": "demo/"}
		if name == "hunch_delete" {
			args = map[string]any{"key": "demo/input"}
		}
		out, msg := call(name, args)
		if msg != "" || out["state"] != "blocked" || out["approval_url"] != nil {
			t.Fatal(name, out, msg)
		}
		item := out["items"].([]any)[0].(map[string]any)
		if item["key"] != "demo/input" || item["data"] != nil || item["summary"] != nil || item["blockers"].([]any)[0] != "other" {
			t.Fatal(item)
		}
	}
	if out, msg := call("hunch_delete_preview", map[string]any{"key": "other"}); msg != "" || out["state"] != "preview" {
		t.Fatal(out, msg)
	}
	if _, msg := call("hunch_delete", map[string]any{"key": "other"}); !strings.Contains(msg, "OAuth") {
		t.Fatal(msg)
	}
	if _, msg := call("hunch_recall", map[string]any{"key": "other"}); msg != "" {
		t.Fatal(msg)
	}
}
