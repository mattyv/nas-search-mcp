package memory

import (
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// The private socket only dispatches HunchSocketOp operations. The owner
// editor calls Store directly for detail, edit and delete.
func hunchDependents(ctx context.Context, q queryer, scope, key string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT child FROM hunch_edges WHERE scope=? AND parent=? ORDER BY child`, scope, key)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	var children []string
	for rows.Next() {
		var child string
		if err := rows.Scan(&child); err != nil {
			return nil, internal(err)
		}
		children = append(children, child)
	}
	return children, rows.Err()
}

// Keys are user content. Keep only a digest and version in the owner audit
// so an old editor tab cannot overwrite a new component after delete/recreate.
func hunchDigest(scope, key string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(scope+"\x00"+key)))
}

func nextAfterDeletion(ctx context.Context, q queryer, scope, key string) (int, error) {
	var version int
	err := q.QueryRowContext(ctx, `SELECT coalesce(max(json_extract(extra,'$.version')),0) FROM forget_audit WHERE kind IN ('hunch','hunch-expiry') AND target_id=?`, hunchDigest(scope, key)).Scan(&version)
	if err != nil {
		return 0, internal(err)
	}
	_, next := policy.CheckpointWrite(version, version)
	return next, nil
}

func eraseHunch(ctx context.Context, q queryer, scope, key string) error {
	for _, stmt := range []string{
		`DELETE FROM hunch_edges WHERE scope=? AND child=?`,
		`DELETE FROM hunch_revisions WHERE scope=? AND key=?`,
		`DELETE FROM hunch_heads WHERE scope=? AND key=?`,
	} {
		if _, err := q.ExecContext(ctx, stmt, scope, key); err != nil {
			return internal(err)
		}
	}
	return nil
}

func (s *Store) deleteHunch(ctx context.Context, q queryer, r hunchRequest) error {
	item, err := hunchGet(ctx, q, r.Scope, r.Key)
	if err != nil {
		return err
	}
	var n int
	if err := q.QueryRowContext(ctx, `SELECT count(*) FROM hunch_edges WHERE scope=? AND parent=?`, r.Scope, r.Key).Scan(&n); err != nil {
		return internal(err)
	}
	if !policy.HunchDelete(r.Expected, item.Version, n) {
		return memoryapi.ErrConflict
	}
	if err := eraseHunch(ctx, q, r.Scope, r.Key); err != nil {
		return err
	}
	_, err = q.ExecContext(ctx, `INSERT INTO forget_audit(kind,target_id,actor,at,extra) VALUES('hunch',?,?,?,json_object('version',?))`, hunchDigest(r.Scope, r.Key), memoryapi.ActorUser, ms(s.now()), item.Version)
	if err != nil {
		return internal(err)
	}
	return nil
}

// Expire only explicitly marked heads, never a pre-upgrade key sharing the
// prefix. Commit separately so a subsequent not-found response cannot roll
// back expiry. Check links too in case a downgraded writer added consumers.
func (s *Store) expireHunch(ctx context.Context, scope string) error {
	now := ms(s.now())
	return s.tx(ctx, func(q queryer) error {
		rows, err := q.QueryContext(ctx, `SELECT key,version,json_extract(extra,'$.scratch_at'),
 (SELECT count(*) FROM hunch_edges e WHERE e.scope=h.scope AND e.parent=h.key)
 FROM hunch_heads h WHERE scope=? AND json_extract(extra,'$.scratch_at')<=?`, scope, now-policy.HunchExpiryMS(0))
		if err != nil {
			return internal(err)
		}
		defer rows.Close()
		type expiredHead struct {
			key     string
			version int
		}
		var expired []expiredHead
		for rows.Next() {
			var key string
			var version, n int
			var updated int64
			if err := rows.Scan(&key, &version, &updated, &n); err != nil {
				return internal(err)
			}
			if policy.HunchExpired(key, now-updated) && policy.HunchDelete(version, version, n) {
				expired = append(expired, expiredHead{key, version})
			}
		}
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		for _, head := range expired {
			// Retain a single hash/version marker per expired key. Leave owner
			// deletion records untouched, even across several scratch lifetimes.
			digest := hunchDigest(scope, head.key)
			if _, err := q.ExecContext(ctx, `DELETE FROM forget_audit WHERE kind='hunch-expiry' AND target_id=?`, digest); err != nil {
				return internal(err)
			}
			if _, err := q.ExecContext(ctx, `INSERT INTO forget_audit(kind,target_id,actor,at,extra) VALUES('hunch-expiry',?,'system',?,json_object('version',?))`, digest, now, head.version); err != nil {
				return internal(err)
			}
			if err := eraseHunch(ctx, q, scope, head.key); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) putHunchBatch(ctx context.Context, q queryer, r hunchRequest) (memoryapi.HunchResult, error) {
	var out memoryapi.HunchResult
	if !policy.HunchBatchSize(len(r.Batch)) {
		return out, invalid("supply 1 to 12 Hunch writes")
	}
	for i, write := range r.Batch {
		if !policy.HunchBatchOp(write.Op) || !hunchLabel(write.Key, 160) || len(write.Batch) != 0 {
			return out, invalid("invalid write at position %d", i+1)
		}
		write.Scope = r.Scope
		item, duplicate, err := s.putHunch(ctx, q, write)
		if err != nil {
			return out, fmt.Errorf("write %d: %w", i+1, err)
		}
		out.Duplicate = out.Duplicate || duplicate
		out.Items = append(out.Items, item)
	}
	// Later operations may replace a key or invalidate an earlier result.
	// Preserve each operation's payload but report freshness at commit.
	for i, item := range out.Items {
		var latest int
		var stale bool
		if err := q.QueryRowContext(ctx, `SELECT version,stale FROM hunch_heads WHERE scope=? AND key=?`, r.Scope, item.Key).Scan(&latest, &stale); err != nil {
			return out, internal(err)
		}
		out.Items[i].Stale = !policy.HunchInput(item.Version, latest, stale)
	}
	return out, nil
}
