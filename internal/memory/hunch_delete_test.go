package memory

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func TestHunchDeleteExactScopeAndSelection(t *testing.T) {
	s, clock := newStore(t)
	expectHunch(t, s, draftHunch("scratch/expired"), nil)
	clock.advance(25 * time.Hour)
	for _, r := range []hunchRequest{
		{Scope: "personal"},
		{Scope: "personal", Key: "a", Prefix: "a/"},
		{Scope: "personal", Prefix: "a"},
		{Scope: "personal", Prefix: "/"},
	} {
		r.Op = "delete_preview"
		expectHunch(t, s, r, memoryapi.ErrInvalid)
	}
	r := hunchRequest{Op: "delete_preview", Scope: "personal", Key: "missing"}
	expectHunch(t, s, r, memoryapi.ErrNotFound)
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM hunch_heads WHERE key='scratch/expired'").Scan(&count); err != nil || count != 1 {
		t.Fatal("preview mutated storage", count, err)
	}
	a := draftHunch("a")
	expectHunch(t, s, a, nil)
	a.Scope = "personal/other"
	expectHunch(t, s, a, nil)
	r.Key = a.Key
	p := expectHunch(t, s, r, nil).DeletePreview
	if p == nil || p.Key != "a" || p.Scope != r.Scope || len(p.Items) != 1 || p.Digest == "" {
		t.Fatal(p)
	}
	r.Op, r.DeleteDigest = "delete_confirm", p.Digest
	if _, err := s.Hunch(ctx, work, r); !errors.Is(err, memoryapi.ErrScope) {
		t.Fatal(err)
	}
	r.Scope = a.Scope
	expectHunch(t, s, r, memoryapi.ErrConflict)
	r.Scope = "personal"
	expectHunch(t, s, r, nil)
	r.Op = "recall"
	expectHunch(t, s, r, memoryapi.ErrNotFound)
	r.Scope = a.Scope
	expectHunch(t, s, r, nil)
}

func TestHunchDeleteFolder(t *testing.T) {
	s, _ := newStore(t)
	for _, key := range []string{"a%_/base", "A%_/base", "abc/base", "a%_", "a%_suffix/base", "unrelated"} {
		expectHunch(t, s, draftHunch(key), nil)
	}
	parent := draftHunch("a%_/base")
	parent.Expected = 1
	expectHunch(t, s, parent, nil)
	child := draftHunch("a%_/deep/dep")
	child.Inputs = map[string]int{parent.Key: 2, "unrelated": 1}
	expectHunch(t, s, child, nil)
	preview := hunchRequest{Op: "delete_preview", Scope: "personal", Prefix: "a%_/"}
	plan := expectHunch(t, s, preview, nil).DeletePreview
	if plan == nil || plan.Prefix != preview.Prefix || len(plan.Items) != 2 {
		t.Fatal(plan)
	}
	a, b := plan.Items[0], plan.Items[1]
	if a.Key != parent.Key || a.Version != 2 || a.Revisions != 2 || len(a.Dependents) != 1 || a.Dependents[0] != child.Key || len(a.Blockers) != 0 || b.Key != child.Key || b.Inputs[parent.Key] != 2 || b.Inputs["unrelated"] != 1 {
		t.Fatal(plan)
	}
	if got := expectHunch(t, s, preview, nil).DeletePreview; got.Digest != plan.Digest {
		t.Fatal("unstable digest")
	}
	confirm := preview
	confirm.Op = "delete_confirm"
	expectHunch(t, s, confirm, memoryapi.ErrConflict)
	confirm.DeleteDigest = plan.Digest
	outside := draftHunch("outside")
	outside.Inputs = map[string]int{parent.Key: 2}
	expectHunch(t, s, outside, nil)
	blocked := expectHunch(t, s, preview, nil).DeletePreview
	if blocked.Digest == plan.Digest || len(blocked.Items[0].Blockers) != 1 || blocked.Items[0].Blockers[0] != outside.Key {
		t.Fatal(blocked)
	}
	expectHunch(t, s, confirm, memoryapi.ErrConflict)
	confirm.DeleteDigest = blocked.Digest
	expectHunch(t, s, confirm, memoryapi.ErrConflict)
	outside.Expected, outside.Inputs = 1, nil
	expectHunch(t, s, outside, nil)
	child.Expected = 1
	expectHunch(t, s, child, nil)
	confirm.DeleteDigest = plan.Digest
	expectHunch(t, s, confirm, memoryapi.ErrConflict)
	confirm.DeleteDigest = expectHunch(t, s, preview, nil).DeletePreview.Digest
	expectHunch(t, s, draftHunch("a%_/new"), nil)
	expectHunch(t, s, confirm, memoryapi.ErrConflict)
	confirm.DeleteDigest = expectHunch(t, s, preview, nil).DeletePreview.Digest
	expectHunch(t, s, confirm, nil)
	expectHunch(t, s, preview, memoryapi.ErrNotFound)
	for _, key := range []string{"A%_/base", "abc/base", "a%_", "a%_suffix/base", "unrelated", "outside"} {
		expectHunch(t, s, hunchRequest{Op: "recall", Scope: "personal", Key: key}, nil)
	}
	var audits int
	if err := s.db.QueryRow("SELECT count(*) FROM forget_audit WHERE kind='hunch' AND actor='user'").Scan(&audits); err != nil || audits != 3 {
		t.Fatal(audits, err)
	}
	parent.Expected = 0
	if item := expectHunch(t, s, parent, nil).Items[0]; item.Version != 3 {
		t.Fatal(item)
	}
}

func TestHunchDeleteRollback(t *testing.T) {
	s, _ := newStore(t)
	expectHunch(t, s, draftHunch("p/a"), nil)
	child := draftHunch("p/b")
	child.Inputs = map[string]int{"p/a": 1}
	expectHunch(t, s, child, nil)
	r := hunchRequest{Op: "delete_preview", Scope: "personal", Prefix: "p/"}
	p := expectHunch(t, s, r, nil).DeletePreview
	if _, err := s.db.Exec(`CREATE TRIGGER deny_second BEFORE DELETE ON hunch_heads WHEN OLD.key='p/b' BEGIN SELECT RAISE(ABORT,'fixture'); END`); err != nil {
		t.Fatal(err)
	}
	r.Op, r.DeleteDigest = "delete_confirm", p.Digest
	if _, err := s.Hunch(ctx, personal, r); err == nil {
		t.Fatal("expected rollback")
	}
	r.Op = "delete_preview"
	if got := expectHunch(t, s, r, nil).DeletePreview; got.Digest != p.Digest {
		t.Fatal("partial deletion", got)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM forget_audit").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestHunchDeleteLimits(t *testing.T) {
	s, _ := newStore(t)
	// 45 parents and five children with 40 inputs each, all internal.
	inputs := map[string]int{}
	for i := 0; i < 45; i++ {
		key := fmt.Sprintf("group/%02d", i)
		expectHunch(t, s, draftHunch(key), nil)
		if i < 40 {
			inputs[key] = 1
		}
	}
	for i := 0; i < 5; i++ {
		child := draftHunch(fmt.Sprintf("group/child%d", i))
		child.Inputs = inputs
		expectHunch(t, s, child, nil)
	}
	r := hunchRequest{Op: "delete_preview", Scope: "personal", Prefix: "group/"}
	if p := expectHunch(t, s, r, nil).DeletePreview; len(p.Items) != 50 {
		t.Fatal(len(p.Items))
	}
	outside := draftHunch("outside")
	outside.Inputs = map[string]int{"group/01": 1}
	expectHunch(t, s, outside, nil)
	expectHunch(t, s, r, memoryapi.ErrInvalid)
	outside.Expected, outside.Inputs = 1, nil
	expectHunch(t, s, outside, nil)
	expectHunch(t, s, draftHunch("group/overflow"), nil)
	expectHunch(t, s, r, memoryapi.ErrInvalid)
}

func TestHunchDeleteBindsSelectorAndCurrentLinks(t *testing.T) {
	s, _ := newStore(t)
	key := draftHunch("測試/only")
	expectHunch(t, s, key, nil)
	single := hunchRequest{Op: "delete_preview", Scope: key.Scope, Key: key.Key}
	folder := hunchRequest{Op: "delete_preview", Scope: key.Scope, Prefix: "測試/"}
	one := expectHunch(t, s, single, nil).DeletePreview
	group := expectHunch(t, s, folder, nil).DeletePreview
	if one.Digest == group.Digest {
		t.Fatal("digest did not bind the requested selector")
	}
	single.Op, single.DeleteDigest = "delete_confirm", group.Digest
	expectHunch(t, s, single, memoryapi.ErrConflict)
	child := draftHunch("independent")
	child.Inputs = map[string]int{key.Key: 1}
	expectHunch(t, s, child, nil)
	single.DeleteDigest = one.Digest
	expectHunch(t, s, single, memoryapi.ErrConflict)
	child.Expected, child.Inputs = 1, nil
	expectHunch(t, s, child, nil)
	expectHunch(t, s, single, nil)
	key.Expected = 0
	expectHunch(t, s, key, nil)
	expectHunch(t, s, single, memoryapi.ErrConflict)
}
