package memory

import (
	"errors"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func draftHunch(key string) hunchRequest {
	return hunchRequest{Scope: "personal", Key: key, Op: "save", Summary: "sample", Source: "source", Data: []byte(`{"name":"original"}`)}
}

func expectHunch(t *testing.T, s *Store, r hunchRequest, want error) memoryapi.HunchResult {
	t.Helper()
	result, err := s.Hunch(ctx, personal, r)
	if !errors.Is(err, want) {
		t.Fatalf("%s %s: got %v, want %v", r.Op, r.Key, err, want)
	}
	return result
}

func TestHunchOwnerVersions(t *testing.T) {
	s, _ := newStore(t)
	r := draftHunch("deploy/cause")
	r.Verified = true
	if item := expectHunch(t, s, r, nil).Items[0]; item.Origin != "assumed" {
		t.Fatal(item)
	}
	r.Op, r.Expected, r.Data = "edit", 1, []byte(`{"name":"verified"}`)
	if item := expectHunch(t, s, r, nil).Items[0]; item.Origin != "verified" {
		t.Fatal(item)
	}
	expectHunch(t, s, r, memoryapi.ErrConflict)
	child := draftHunch("deploy/plan")
	child.Inputs = map[string]int{r.Key: 2}
	if item := expectHunch(t, s, child, nil).Items[0]; item.Origin != "derived" {
		t.Fatal(item)
	}
	r.Op, r.Limit = "detail", 1
	page := expectHunch(t, s, r, nil)
	if !page.More || len(page.Items) != 1 || page.Items[0].Origin != "verified" || string(page.Items[0].Data) != string(r.Data) || len(page.Dependents) != 1 || page.Dependents[0] != child.Key {
		t.Fatal(page)
	}
	r.Offset = 1
	page = expectHunch(t, s, r, nil)
	if page.More || len(page.Items) != 1 || page.Items[0].Origin != "assumed" || string(page.Items[0].Data) != string(draftHunch("").Data) {
		t.Fatal(page)
	}
	r.Op, r.Expected = "delete", 2
	expectHunch(t, s, r, memoryapi.ErrConflict)
	child.Op, child.Expected = "delete", 1
	expectHunch(t, s, child, nil)
	r.Expected = 1
	expectHunch(t, s, r, memoryapi.ErrConflict)
	r.Expected = 2
	r.Scope = "other"
	expectHunch(t, s, r, memoryapi.ErrScope)
	r.Scope = "personal"
	expectHunch(t, s, r, nil)
	r.Op = "recall"
	expectHunch(t, s, r, memoryapi.ErrNotFound)
	if item := expectHunch(t, s, draftHunch(r.Key), nil).Items[0]; item.Version <= 2 {
		t.Fatal("deleted version reused", item)
	}
}

func TestHunchScratchExpiry(t *testing.T) {
	s, clock := newStore(t)
	r := draftHunch("scratch/demo")
	first := expectHunch(t, s, r, nil).Items[0]
	if first.ExpiresAt == nil || !first.ExpiresAt.Equal(clock.now().Add(24*time.Hour)) {
		t.Fatal(first)
	}
	permanent := draftHunch("smoketest/demo")
	if item := expectHunch(t, s, permanent, nil).Items[0]; item.ExpiresAt != nil {
		t.Fatal(item)
	}
	link := draftHunch("regular")
	link.Inputs = map[string]int{r.Key: 1}
	expectHunch(t, s, link, memoryapi.ErrInvalid)
	link.Key, link.Inputs = "scratch/other", map[string]int{permanent.Key: 1}
	expectHunch(t, s, link, memoryapi.ErrInvalid)
	clock.advance(23 * time.Hour)
	r.Expected = 1
	expectHunch(t, s, r, nil)
	clock.advance(1 * time.Hour)
	r.Op = "recall"
	if item := expectHunch(t, s, r, nil).Items[0]; item.Version != 2 || item.ExpiresAt == nil || !item.ExpiresAt.Equal(clock.now().Add(23*time.Hour)) {
		t.Fatal(item)
	}
	clock.advance(23 * time.Hour)
	expectHunch(t, s, r, memoryapi.ErrNotFound)
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM hunch_revisions WHERE key=?", r.Key).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	permanent.Op = "recall"
	expectHunch(t, s, permanent, nil)
}

func TestHunchAtomicBatch(t *testing.T) {
	s, _ := newStore(t)
	base := draftHunch("rate")
	base.Op, base.Event, base.Successes = "observe", "demo", 2
	derived := draftHunch("conclusion")
	derived.Inputs = map[string]int{"rate": 1}
	batch := hunchRequest{Scope: "personal", Op: "batch", Batch: []hunchRequest{base, derived, derived}}
	expectHunch(t, s, batch, memoryapi.ErrConflict)
	expectHunch(t, s, hunchRequest{Scope: "personal", Op: "recall", Key: "rate"}, memoryapi.ErrNotFound)
	batch.Batch[2].Op = "edit"
	expectHunch(t, s, batch, memoryapi.ErrInvalid)
	batch.Batch = batch.Batch[:2]
	batch.Batch[0].Scope = "personal/other"
	result := expectHunch(t, s, batch, nil)
	if len(result.Items) != 2 || result.Items[0].Origin != "observed" || result.Items[1].Origin != "derived" {
		t.Fatal(result)
	}
	expectHunch(t, s, hunchRequest{Scope: "personal/other", Op: "recall", Key: "rate"}, memoryapi.ErrNotFound)
}

func TestHunchStalePageAndLegacyKeys(t *testing.T) {
	s, clock := newStore(t)
	r := draftHunch("scratch/pre-existing")
	expectHunch(t, s, r, nil)
	if _, err := s.db.Exec("UPDATE hunch_heads SET extra='{}'"); err != nil {
		t.Fatal(err)
	}
	clock.advance(25 * time.Hour)
	r.Expected = 1
	if item := expectHunch(t, s, r, nil).Items[0]; item.ExpiresAt != nil {
		t.Fatal(item)
	}
	rate := hunchRequest{Scope: "personal", Op: "observe", Key: "rate", Event: "one", Source: "fixture", Successes: 3}
	expectHunch(t, s, rate, nil)
	for _, name := range []string{"first", "second"} {
		child := draftHunch(name)
		child.Inputs = map[string]int{rate.Key: 1}
		expectHunch(t, s, child, nil)
	}
	rate.Event = "two"
	expectHunch(t, s, rate, nil)
	rate.Op = "history"
	history := expectHunch(t, s, rate, nil)
	if len(history.Items) != 2 || history.Items[0].Successes != 6 || history.Items[1].Successes != 3 {
		t.Fatal(history)
	}
	page := hunchRequest{Scope: "personal", Op: "search", StaleOnly: true, Limit: 1}
	first := expectHunch(t, s, page, nil)
	if !first.More || len(first.Items) != 1 || first.Items[0].Key != "first" || first.Items[0].Origin != "derived" {
		t.Fatal(first)
	}
	page.Offset = 1
	second := expectHunch(t, s, page, nil)
	if second.More || len(second.Items) != 1 || second.Items[0].Key != "second" {
		t.Fatal(second)
	}
}

func TestHunchLegacyLinksAndExpiryVersions(t *testing.T) {
	s, clock := newStore(t)
	legacy := draftHunch("scratch/legacy")
	expectHunch(t, s, legacy, nil)
	if _, err := s.db.Exec("UPDATE hunch_heads SET extra='{}'"); err != nil {
		t.Fatal(err)
	}
	stable := draftHunch("stable")
	expectHunch(t, s, stable, nil)
	legacy.Expected = 1
	legacy.Inputs = map[string]int{stable.Key: 1}
	expectHunch(t, s, legacy, nil)
	child := draftHunch("derived")
	child.Inputs = map[string]int{legacy.Key: 2}
	expectHunch(t, s, child, nil)
	scratch := draftHunch("scratch/tmp")
	expectHunch(t, s, scratch, nil)
	clock.advance(24 * time.Hour)
	if next := expectHunch(t, s, scratch, nil).Items[0].Version; next != 2 {
		t.Fatalf("expired version reused, got %d", next)
	}
	scratch.Op, scratch.Expected = "delete", 1
	expectHunch(t, s, scratch, memoryapi.ErrConflict)
}

func TestHunchBatchCannotVerify(t *testing.T) {
	s, _ := newStore(t)
	r := draftHunch("test")
	r.Verified = true
	result := expectHunch(t, s, hunchRequest{Scope: "personal", Op: "batch", Verified: true, Batch: []hunchRequest{r}}, nil)
	if len(result.Items) != 1 || result.Items[0].Origin != "assumed" {
		t.Fatal(result)
	}
	r.Op = "detail"
	if item := expectHunch(t, s, r, nil).Items[0]; item.Origin != "assumed" {
		t.Fatal(item)
	}
}

func TestHunchBatchFinalFreshness(t *testing.T) {
	s, _ := newStore(t)
	source := draftHunch("source")
	derived := draftHunch("derived")
	derived.Inputs = map[string]int{source.Key: 1}
	update := source
	update.Expected = 1
	result := expectHunch(t, s, hunchRequest{Scope: "personal", Op: "batch", Batch: []hunchRequest{source, derived, update}}, nil)
	if len(result.Items) != 3 || !result.Items[0].Stale || !result.Items[1].Stale || result.Items[2].Stale {
		t.Fatal(result)
	}
}
