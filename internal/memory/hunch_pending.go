package memory

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"sync"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// Pending requests live in the memory process, outside the assistant socket.
// A token only identifies an intent. Only the private editor can review/apply.
type deleteIntent struct {
	scope, key, prefix, digest string
	expires                    time.Time
	reviewed                   bool
}
type deleteIntents struct {
	sync.Mutex
	byHash map[[32]byte]deleteIntent
}

func (s *Store) pendingDeletion(ctx context.Context, roots []string, r hunchRequest) (memoryapi.HunchResult, error) {
	var empty memoryapi.HunchResult
	pending := &s.deletions
	pending.Lock()
	defer pending.Unlock()
	now := s.now()
	for k, v := range pending.byHash {
		if !policy.HunchReviewActive(now.UnixNano(), v.expires.UnixNano()) {
			delete(pending.byHash, k)
		}
	}
	if r.Op == "delete_stage" {
		if !policy.HunchReviewSpace(len(pending.byHash)) {
			return empty, invalid("too many pending reviews")
		}
		out, err := s.Hunch(ctx, roots, hunchRequest{Op: "delete_preview", Scope: r.Scope, Key: r.Key, Prefix: r.Prefix})
		if err != nil {
			return empty, err
		}
		p := out.DeletePreview
		blockers := 0
		for _, item := range p.Items {
			blockers += len(item.Blockers)
		}
		if !policy.HunchDeleteReady(r.DeleteDigest, p.Digest, blockers) {
			return empty, memoryapi.ErrConflict
		}
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return empty, internal(err)
		}
		token := base64.RawURLEncoding.EncodeToString(raw[:])
		if pending.byHash == nil {
			pending.byHash = make(map[[32]byte]deleteIntent)
		}
		pending.byHash[sha256.Sum256([]byte(token))] = deleteIntent{scope: p.Scope, key: p.Key, prefix: p.Prefix, digest: p.Digest, expires: now.Add(5 * time.Minute)}
		return memoryapi.HunchResult{DeleteToken: token}, nil
	}
	k := sha256.Sum256([]byte(r.DeleteToken))
	v, ok := pending.byHash[k]
	if !ok {
		return empty, memoryapi.ErrNotFound
	}
	if err := writeScope(v.scope, roots); err != nil {
		return empty, err
	}
	req := hunchRequest{Op: "delete_preview", Scope: v.scope, Key: v.key, Prefix: v.prefix, DeleteDigest: v.digest}
	if r.Op == "delete_review" {
		out, err := s.Hunch(ctx, roots, req)
		if err != nil {
			return empty, err
		}
		if !policy.HunchDeleteReady(v.digest, out.DeletePreview.Digest, 0) {
			delete(pending.byHash, k)
			return empty, memoryapi.ErrConflict
		}
		v.reviewed = true
		pending.byHash[k] = v
		return out, nil
	}
	if !policy.HunchCanApply(r.Op, v.reviewed, v.key+v.prefix, r.Confirm) {
		return empty, memoryapi.ErrInvalid
	}
	// Consume even if a concurrent change forces a new preview.
	delete(pending.byHash, k)
	req.Op = "delete_confirm"
	return s.Hunch(ctx, roots, req)
}
