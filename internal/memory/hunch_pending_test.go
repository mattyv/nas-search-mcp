package memory

import (
	"errors"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

func TestHunchDeletePending(t *testing.T) {
	s, clock := newStore(t)
	one := draftHunch("demo/one")
	expectHunch(t, s, one, nil)
	req := hunchRequest{Op: "delete_preview", Prefix: "demo/", Scope: "personal"}
	preview := expectHunch(t, s, req, nil).DeletePreview
	req.Op = "delete_stage"
	req.DeleteDigest = "wrong"
	expectHunch(t, s, req, memoryapi.ErrConflict)
	req.DeleteDigest = preview.Digest
	stage := func() hunchRequest {
		token := expectHunch(t, s, req, nil).DeleteToken
		if len(token) != 43 {
			t.Fatal("missing review token")
		}
		return hunchRequest{Op: "delete_review", DeleteToken: token}
	}
	rev := stage()
	if _, err := s.Hunch(ctx, []string{"work"}, rev); !errors.Is(err, memoryapi.ErrScope) {
		t.Fatal(err)
	}
	apply := rev
	apply.Op = "delete_apply"
	apply.Confirm = "demo/"
	expectHunch(t, s, apply, memoryapi.ErrInvalid)
	expectHunch(t, s, rev, nil)
	apply.Confirm = "demo"
	expectHunch(t, s, apply, memoryapi.ErrInvalid)
	apply.Confirm = "demo/"
	clock.advance(5 * time.Minute)
	expectHunch(t, s, apply, memoryapi.ErrNotFound)
	rev = stage()
	expectHunch(t, s, rev, nil)
	apply.DeleteToken = rev.DeleteToken
	// Neither scope nor key on the confirmation can redirect this request.
	other := draftHunch("elsewhere")
	expectHunch(t, s, other, nil)
	apply.Scope = "work"
	apply.Key = "elsewhere"
	expectHunch(t, s, apply, nil)
	expectHunch(t, s, apply, memoryapi.ErrNotFound)
	expectHunch(t, s, hunchRequest{Op: "recall", Scope: "personal", Key: one.Key}, memoryapi.ErrNotFound)
	expectHunch(t, s, hunchRequest{Op: "recall", Scope: "personal", Key: other.Key}, nil)
}

func TestHunchDeletePendingChange(t *testing.T) {
	s, _ := newStore(t)
	expectHunch(t, s, draftHunch("demo/a"), nil)
	req := hunchRequest{Op: "delete_preview", Scope: "personal", Prefix: "demo/"}
	req.DeleteDigest = expectHunch(t, s, req, nil).DeletePreview.Digest
	req.Op = "delete_stage"
	rev := hunchRequest{Op: "delete_review", DeleteToken: expectHunch(t, s, req, nil).DeleteToken}
	expectHunch(t, s, rev, nil)
	expectHunch(t, s, draftHunch("demo/b"), nil)
	rev.Op = "delete_apply"
	rev.Confirm = "demo/"
	expectHunch(t, s, rev, memoryapi.ErrConflict)
	expectHunch(t, s, rev, memoryapi.ErrNotFound)
	for _, k := range []string{"demo/a", "demo/b"} {
		expectHunch(t, s, hunchRequest{Op: "recall", Scope: "personal", Key: k}, nil)
	}
}
