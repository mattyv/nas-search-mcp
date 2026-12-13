package memory

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func TestHunchDependencies(t *testing.T) {
	s, _ := newStore(t)
	call := func(op, key string, version int, inputs map[string]int, want error) []memoryapi.HunchItem {
		t.Helper()
		r := memoryapi.HunchRequest{Op: op, Scope: "personal/test", Key: key, Expected: version, Summary: "Test", Source: "demo", Inputs: inputs, Data: json.RawMessage(`{"x":1}`), Design: "b"}
		out, err := s.Hunch(ctx, personal, r)
		if !errors.Is(err, want) {
			t.Fatalf("%s %s: got %v, want %v", op, key, err, want)
		}
		return out.Items
	}
	call("save", "a", 0, nil, nil)
	call("save", "b", 0, map[string]int{"a": 1}, nil)
	call("save", "c", 0, map[string]int{"b": 1}, nil)
	call("save", "a", 1, map[string]int{"c": 1}, memoryapi.ErrInvalid)
	call("save", "a", 0, nil, memoryapi.ErrConflict)
	if pair := call("investigate", "a", 0, nil, nil); len(pair) != 2 || pair[1].Key != "b" || pair[0].Key != "a" {
		t.Fatal(pair)
	}
	call("save", "a", 1, nil, nil)
	call("investigate", "a", 0, nil, memoryapi.ErrConflict)
	if got := call("recall", "c", 0, nil, nil); len(got) != 1 || !got[0].Stale || got[0].Inputs["b"] != 1 {
		t.Fatal(got)
	}
	call("save", "x", 0, map[string]int{"b": 1}, memoryapi.ErrConflict)
	call("save", "b", 1, map[string]int{"a": 1}, memoryapi.ErrConflict)
	call("save", "b", 1, map[string]int{"a": 2}, nil)
	if got := call("recall", "c", 0, nil, nil); !got[0].Stale {
		t.Fatal(got)
	}
	call("save", "c", 1, map[string]int{"b": 2}, nil)
	if got := call("history", "c", 0, nil, nil); len(got) != 2 || got[0].Version != 2 || got[1].Inputs["b"] != 1 {
		t.Fatal(got)
	}
	if got := call("search", "", 0, nil, nil); len(got) != 3 || len(got[0].Data) > 0 || got[0].Stale {
		t.Fatal(got)
	}
}

func TestHunchScopeAndRetry(t *testing.T) {
	s, _ := newStore(t)
	r := memoryapi.HunchRequest{Scope: "personal", Op: "observe", Key: "build/failure", Source: "ci", Event: "1", Successes: 2, Failures: 8}
	if _, err := s.Hunch(ctx, work, r); !errors.Is(err, memoryapi.ErrScope) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.Hunch(ctx, personal, r)
			if err != nil || len(got.Items) != 1 || got.Items[0].Version != 1 {
				t.Errorf("%+v %v", got, err)
			}
		}()
	}
	wg.Wait()
	r.Event = "2"
	out, err := s.Hunch(ctx, personal, r)
	if err != nil || out.Items[0].Successes != 4 || out.Items[0].Failures != 16 {
		t.Fatal(out, err)
	}
	var data struct {
		Alpha, Beta, Trials int
		Mean                float64
	}
	if err := json.Unmarshal(out.Items[0].Data, &data); err != nil || data.Alpha != 5 || data.Beta != 17 || data.Trials != 20 || data.Mean != 5.0/22 {
		t.Fatal(data, err)
	}
	r.Event = "1"
	if got, err := s.Hunch(ctx, personal, r); err != nil || !got.Duplicate || got.Items[0].Version != 2 {
		t.Fatal(got, err)
	}
	r.Successes = 10
	if _, err := s.Hunch(ctx, personal, r); !errors.Is(err, memoryapi.ErrConflict) {
		t.Fatal(err)
	}
	r.Op = "recall"
	if _, err := s.Hunch(ctx, work, r); !errors.Is(err, memoryapi.ErrScope) {
		t.Fatal(err)
	}
	r.Scope = "personal/other"
	if _, err := s.Hunch(ctx, personal, r); !errors.Is(err, memoryapi.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestHunchBoundsAndReload(t *testing.T) {
	s, _ := newStore(t)
	r := memoryapi.HunchRequest{Scope: "personal", Key: "demo", Op: "save", Summary: "test", Source: "demo"}
	for _, data := range []string{`[]`, `null`, `{"token":"ghp_abcdefghijklmnopqrstuvwxyz"}`, `{"token":"ghp_abc\u0064efghijklmnopqrstuvwxyz"}`} {
		r.Data = json.RawMessage(data)
		if _, err := s.Hunch(ctx, personal, r); !errors.Is(err, memoryapi.ErrInvalid) {
			t.Fatalf("unexpected result for %s: %v", data, err)
		}
	}
	r.Data = json.RawMessage(`{"name":"safe"}`)
	if _, err := s.Hunch(ctx, personal, r); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	other, err := Open(Config{Path: s.path})
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	r.Op = "recall"
	got, err := other.Hunch(ctx, personal, r)
	if err != nil || len(got.Items) != 1 || string(got.Items[0].Data) != string(r.Data) {
		t.Fatal(got, err)
	}
}

func TestHunchBackupIncludesPlannerInputs(t *testing.T) {
	s, _ := newStore(t)
	for _, key := range []string{"example", "design"} {
		data, err := os.ReadFile("../hunch/testdata/" + key + ".json")
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.Hunch(ctx, personal, memoryapi.HunchRequest{Op: "save", Scope: "personal", Key: key, Summary: key, Source: "demo", Data: data})
		if err != nil {
			t.Fatal(err)
		}
	}
	path, err := s.Backup(t.TempDir(), 1)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Open(Config{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	pair, err := restored.Hunch(ctx, personal, memoryapi.HunchRequest{Op: "investigate", Scope: "personal", Key: "example", Design: "design"})
	if err != nil || len(pair.Items) != 2 {
		t.Fatal(pair, err)
	}
	for _, item := range pair.Items {
		data, err := os.ReadFile("../hunch/testdata/" + item.Key + ".json")
		if err != nil || string(item.Data) != string(data) {
			t.Fatalf("%s failed to round trip: %v", item.Key, err)
		}
	}
}
