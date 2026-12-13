package memory

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// hunchDeletion runs inside the caller's transaction after scope authorization.
// Rebuild the selection even on confirmation. Never accept caller-supplied rows.
func (s *Store) hunchDeletion(ctx context.Context, q queryer, r hunchRequest) (memoryapi.HunchResult, error) {
	var out memoryapi.HunchResult
	if !policy.HunchDeleteSelector(r.Key, r.Prefix) || !hunchLabel(r.Key+r.Prefix, 160) {
		return out, invalid("supply one key or a folder prefix ending in /")
	}
	p := &memoryapi.HunchDeletePreview{Scope: r.Scope, Key: r.Key, Prefix: r.Prefix}
	if err := collectHunchTargets(ctx, q, p); err != nil {
		return out, err
	}
	blockers, err := collectHunchConsumers(ctx, q, p)
	if err != nil {
		return out, err
	}

	// Items and child lists are ordered in SQL. encoding/json sorts map keys.
	// Digest the exact authorized scope, selector and graph with Digest empty.
	raw, err := json.Marshal(p)
	if err != nil {
		return out, internal(err)
	}
	p.Digest = fmt.Sprintf("%x", sha256.Sum256(raw))
	if r.Op == "delete_confirm" {
		if !policy.HunchDeleteReady(r.DeleteDigest, p.Digest, blockers) {
			return out, memoryapi.ErrConflict
		}
		// Detach inputs only for approved children. The ordinary version and
		// live-dependent checks still run on each key before its audit record.
		for _, item := range p.Items {
			if _, err := q.ExecContext(ctx, `DELETE FROM hunch_edges WHERE scope=? AND child=?`, r.Scope, item.Key); err != nil {
				return out, internal(err)
			}
		}
		for _, item := range p.Items {
			if err := s.deleteHunch(ctx, q, hunchRequest{Scope: r.Scope, Key: item.Key, Expected: item.Version}); err != nil {
				return out, err
			}
		}
	}
	out.DeletePreview = p
	return out, nil
}

// instr matches a literal, case-sensitive prefix including %, _ and Unicode.
// Stop at the first excess row rather than presenting a truncated selection.
func collectHunchTargets(ctx context.Context, q queryer, p *memoryapi.HunchDeletePreview) error {
	condition, selector := "h.key=?", p.Key
	if p.Prefix != "" {
		condition, selector = "instr(h.key,?)=1", p.Prefix
	}
	rows, err := q.QueryContext(ctx, `SELECT h.key,h.version,r.inputs,
 (SELECT count(*) FROM hunch_revisions v WHERE v.scope=h.scope AND v.key=h.key)`+hunchFrom+
		" AND "+condition+" ORDER BY h.key", p.Scope, selector)
	if err != nil {
		return internal(err)
	}
	defer rows.Close()
	links := 0
	for rows.Next() {
		var item memoryapi.HunchDeleteItem
		var inputs string
		if err := rows.Scan(&item.Key, &item.Version, &inputs, &item.Revisions); err != nil {
			return internal(err)
		}
		if err := json.Unmarshal([]byte(inputs), &item.Inputs); err != nil {
			return internal(err)
		}
		links += len(item.Inputs)
		if !policy.HunchDeleteSize(len(p.Items)+1, links) {
			return invalid("delete preview exceeds 50 keys or 200 links")
		}
		p.Items = append(p.Items, item)
	}
	if err := rows.Err(); err != nil {
		return internal(err)
	}
	if len(p.Items) == 0 {
		return memoryapi.ErrNotFound
	}
	return nil
}

// An internal link appears both in Inputs and Dependents. Count it once,
// at the input end. External consumers add a link and prevent deletion.
func collectHunchConsumers(ctx context.Context, q queryer, p *memoryapi.HunchDeletePreview) (int, error) {
	links, blockers := 0, 0
	for _, item := range p.Items {
		links += len(item.Inputs)
	}
	for i := range p.Items {
		item := &p.Items[i]
		rows, err := q.QueryContext(ctx, `SELECT child FROM hunch_edges WHERE scope=? AND parent=? ORDER BY child`, p.Scope, item.Key)
		if err != nil {
			return 0, internal(err)
		}
		for rows.Next() {
			var child string
			if err := rows.Scan(&child); err != nil {
				rows.Close()
				return 0, internal(err)
			}
			if policy.HunchDeleteExternal(child, p.Key, p.Prefix) {
				blockers++
				if !policy.HunchDeleteSize(len(p.Items), links+blockers) {
					rows.Close()
					return 0, invalid("delete preview exceeds 50 keys or 200 links")
				}
				item.Blockers = append(item.Blockers, child)
			}
			item.Dependents = append(item.Dependents, child)
		}
		if err := rows.Err(); err != nil {
			return 0, internal(err)
		}
	}
	return blockers, nil
}
