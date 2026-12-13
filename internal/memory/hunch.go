package memory

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// Each scope has its own graph. Keep immutable payloads separate from the
// current links so a refresh can invalidate downstream results in one query.
const hunchSchema = `
CREATE TABLE IF NOT EXISTS hunch_revisions (
 scope TEXT NOT NULL, key TEXT NOT NULL, version INTEGER NOT NULL,
 kind TEXT NOT NULL, summary TEXT NOT NULL, source TEXT NOT NULL,
 event TEXT, ds INTEGER NOT NULL, df INTEGER NOT NULL,
 successes INTEGER NOT NULL, failures INTEGER NOT NULL,
 data TEXT NOT NULL, inputs TEXT NOT NULL, updated_at INTEGER NOT NULL,
 extra TEXT NOT NULL DEFAULT '{}',
 PRIMARY KEY(scope,key,version), UNIQUE(scope,key,event));
CREATE TABLE IF NOT EXISTS hunch_heads (
 scope TEXT NOT NULL, key TEXT NOT NULL, version INTEGER NOT NULL,
 stale INTEGER NOT NULL DEFAULT 0, extra TEXT NOT NULL DEFAULT '{}',
 PRIMARY KEY(scope,key));
CREATE TABLE IF NOT EXISTS hunch_edges (
 scope TEXT NOT NULL, child TEXT NOT NULL, parent TEXT NOT NULL,
 extra TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(scope,child,parent));
CREATE INDEX IF NOT EXISTS hunch_reverse ON hunch_edges(scope,parent);
CREATE INDEX IF NOT EXISTS hunch_expiry ON hunch_heads(scope,json_extract(extra,'$.scratch_at'));
CREATE INDEX IF NOT EXISTS hunch_forgotten ON forget_audit(kind,target_id);`

type hunchRequest = memoryapi.HunchRequest
type hunchItem = memoryapi.HunchItem

func (s *Store) Hunch(ctx context.Context, roots []string, r hunchRequest) (memoryapi.HunchResult, error) {
	if r.Op == "delete_stage" || r.Op == "delete_review" || r.Op == "delete_apply" {
		return s.pendingDeletion(ctx, roots, r)
	}
	var out memoryapi.HunchResult
	if err := writeScope(r.Scope, roots); err != nil {
		return out, err
	}
	// A preview must be read-only. Even confirmation touches only the
	// approved targets, without triggering unrelated scratch expiry.
	if r.Op == "delete_preview" || r.Op == "delete_confirm" {
		err := s.tx(ctx, func(q queryer) error {
			var err error
			out, err = s.hunchDeletion(ctx, q, r)
			return err
		})
		if err != nil {
			return memoryapi.HunchResult{}, err
		}
		return out, nil
	}
	if r.Op != "search" && r.Op != "batch" && !hunchLabel(r.Key, 160) {
		return out, invalid("supply a valid component key")
	}
	if err := s.expireHunch(ctx, r.Scope); err != nil {
		return out, err
	}
	err := s.tx(ctx, func(q queryer) error {
		var err error
		switch r.Op {
		case "search", "history", "detail":
			out.Items, out.More, err = hunchList(ctx, q, r)
			if err == nil && r.Op == "detail" {
				if len(out.Items) == 0 && r.Offset == 0 {
					return memoryapi.ErrNotFound
				}
				out.Dependents, err = hunchDependents(ctx, q, r.Scope, r.Key)
			}
		case "delete":
			err = s.deleteHunch(ctx, q, r)
		case "batch":
			out, err = s.putHunchBatch(ctx, q, r)
		case "save", "observe", "edit":
			var item hunchItem
			item, out.Duplicate, err = s.putHunch(ctx, q, r)
			out.Items = []hunchItem{item}
		case "recall", "investigate":
			keys := []string{r.Key}
			if r.Op == "investigate" {
				keys = append(keys, r.Design)
			}
			for _, k := range keys {
				item, e := hunchGet(ctx, q, r.Scope, k)
				if e != nil {
					return e
				}
				if r.Op == "investigate" && !policy.HunchInput(item.Version, item.Version, item.Stale) {
					return memoryapi.ErrConflict
				}
				out.Items = append(out.Items, item)
			}
		default:
			return invalid("unknown hunch operation")
		}
		return err
	})
	if err != nil {
		return memoryapi.HunchResult{}, err
	}
	return out, nil
}

func hunchLabel(s string, max int) bool {
	return validLength(s, 1, max) && strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0) && redact(s) == s
}

// Inspect decoded tokens, including object keys and escaped text. Retain
// the original JSON so numbers do not lose precision during persistence.
func validHunchData(data json.RawMessage) bool {
	if len(data) > 65536 || !json.Valid(data) || bytes.TrimSpace(data)[0] != '{' {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	for {
		token, err := dec.Token()
		if err != nil {
			return err == io.EOF
		}
		if value, ok := token.(string); ok && redact(value) != value {
			return false
		}
	}
}

const hunchFields = `r.key,r.version,r.kind,r.summary,r.source,coalesce(r.event,''),r.successes,r.failures,r.updated_at,(h.stale OR r.version<>h.version),
 coalesce(json_extract(r.extra,'$.verified'),0),r.inputs NOT IN ('null','{}'),json_extract(h.extra,'$.scratch_at')`
const hunchFrom = ` FROM hunch_heads h JOIN hunch_revisions r USING(scope,key,version) WHERE h.scope=? `

func scanHunch(row interface{ Scan(...any) error }) (hunchItem, error) {
	var item hunchItem
	var at int64
	var data, inputs string
	var verified, derived bool
	var scratchAt sql.NullInt64
	err := row.Scan(&item.Key, &item.Version, &item.Kind, &item.Summary, &item.Source, &item.Event, &item.Successes, &item.Failures, &at, &item.Stale, &verified, &derived, &scratchAt, &data, &inputs)
	if errors.Is(err, sql.ErrNoRows) {
		return item, memoryapi.ErrNotFound
	}
	if err != nil {
		return item, internal(err)
	}
	item.UpdatedAt = fromMS(at)
	item.Origin = policy.HunchOrigin(verified, item.Kind == "rate", derived)
	if scratchAt.Valid {
		expires := fromMS(policy.HunchExpiryMS(scratchAt.Int64))
		item.ExpiresAt = &expires
	}
	if data != "" {
		item.Data = json.RawMessage(data)
	}
	if err = json.Unmarshal([]byte(inputs), &item.Inputs); err != nil {
		return item, internal(err)
	}
	return item, nil
}

func hunchGet(ctx context.Context, q queryer, scope, key string) (hunchItem, error) {
	return scanHunch(q.QueryRowContext(ctx, "SELECT "+hunchFields+",r.data,r.inputs"+hunchFrom+"AND h.key=?", scope, key))
}

func hunchList(ctx context.Context, q queryer, r hunchRequest) ([]hunchItem, bool, error) {
	if !validLength(r.Query, 0, 400) || r.Offset < 0 {
		return nil, false, invalid("invalid query or offset")
	}
	limit := clampLimit(r.Limit, 10, 50)
	query := "SELECT " + hunchFields + ",'','null'" + hunchFrom + `
 AND instr(lower(r.key || ' ' || r.summary),lower(?))>0 AND (NOT ? OR h.stale) ORDER BY r.updated_at DESC,r.key`
	args := []any{r.Scope, r.Query, r.StaleOnly}
	if r.Op == "history" || r.Op == "detail" {
		body := "''"
		if r.Op == "detail" {
			body = "r.data"
			limit = clampLimit(r.Limit, 10, 10)
		}
		query = "SELECT " + hunchFields + "," + body + `,r.inputs FROM hunch_revisions r
 JOIN hunch_heads h USING(scope,key) WHERE r.scope=? AND r.key=? ORDER BY r.version DESC`
		args = []any{r.Scope, r.Key}
	}
	rows, err := q.QueryContext(ctx, query+" LIMIT ? OFFSET ?", append(args, limit+1, r.Offset)...)
	if err != nil {
		return nil, false, internal(err)
	}
	defer rows.Close()
	list := []hunchItem{}
	for rows.Next() {
		if len(list) == limit {
			return list, true, nil
		}
		item, err := scanHunch(rows)
		if err != nil {
			return nil, false, err
		}
		list = append(list, item)
	}
	return list, false, rows.Err()
}

// Validate payloads before persistence. Reject suspect content rather than
// silently altering structured data or merging redacted event IDs.
func (s *Store) putHunch(ctx context.Context, q queryer, r hunchRequest) (hunchItem, bool, error) {
	item := hunchItem{Key: r.Key, Source: r.Source, UpdatedAt: fromMS(ms(s.now()))}
	if !hunchLabel(r.Source, 500) {
		return item, false, invalid("supply a non-secret source")
	}
	old, err := hunchGet(ctx, q, r.Scope, r.Key)
	if err != nil && !errors.Is(err, memoryapi.ErrNotFound) {
		return item, false, err
	}
	verified := policy.HunchVerified(r.Op, r.Verified)
	temporary := policy.HunchEphemeral(item.Key, old.Version, old.ExpiresAt != nil)
	if r.Op == "edit" {
		r.Op = "save"
	}
	if !policy.HunchKind(old.Kind, r.Op) {
		return item, false, invalid("cannot change component kind")
	}
	var ds, df int
	var event any
	if r.Op == "observe" {
		if !hunchLabel(r.Event, 160) {
			return item, false, invalid("supply a stable event ID")
		}
		var source string
		err := q.QueryRowContext(ctx, `SELECT ds,df,source FROM hunch_revisions WHERE scope=? AND key=? AND event=?`, r.Scope, r.Key, r.Event).Scan(&ds, &df, &source)
		if err == nil {
			if !policy.HunchRetry(ds, df, r.Successes, r.Failures, source, r.Source) {
				return item, false, memoryapi.ErrConflict
			}
			return old, true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return item, false, internal(err)
		}
		ds, df = r.Successes, r.Failures
		a, b, ok := policy.HunchRate(old.Successes, old.Failures, ds, df)
		if !ok {
			return item, false, invalid("invalid binary counts")
		}
		item.Kind, item.Event, event = "rate", r.Event, r.Event
		item.Successes, item.Failures = a-1, b-1
		mean := float64(a) / float64(a+b)
		item.Summary = fmt.Sprintf("Beta-Bernoulli mean %.5g over %d trials", mean, a+b-2)
		item.Data = json.RawMessage(toJSON(map[string]any{"alpha": a, "beta": b, "mean": mean, "trials": a + b - 2}))
		_, item.Version = policy.CheckpointWrite(old.Version, old.Version)
	} else {
		ok, next := policy.CheckpointWrite(old.Version, r.Expected)
		if !ok {
			return item, false, memoryapi.ErrConflict
		}
		if !hunchLabel(r.Summary, 400) || len(r.Inputs) > 50 || !validHunchData(r.Data) {
			return item, false, invalid("supply a summary, up to 50 inputs and a non-secret JSON object up to 64 KiB")
		}
		item.Summary, item.Inputs, item.Kind, item.Data, item.Version = r.Summary, r.Inputs, "component", r.Data, next
		for k, version := range r.Inputs {
			parent, err := hunchGet(ctx, q, r.Scope, k)
			if err != nil {
				return item, false, err
			}
			if !policy.HunchLink(temporary, parent.ExpiresAt != nil) {
				return item, false, invalid("scratch components cannot have inputs or dependents")
			}
			if !policy.HunchInput(version, parent.Version, parent.Stale) {
				return item, false, memoryapi.ErrConflict
			}
		}
	}
	if old.Version == 0 {
		item.Version, err = nextAfterDeletion(ctx, q, r.Scope, r.Key)
		if err != nil {
			return item, false, err
		}
	}
	item.Origin = policy.HunchOrigin(verified, item.Kind == "rate", len(item.Inputs) > 0)
	if temporary {
		expires := fromMS(policy.HunchExpiryMS(ms(item.UpdatedAt)))
		item.ExpiresAt = &expires
	}
	_, err = q.ExecContext(ctx, `INSERT INTO hunch_revisions(scope,key,version,kind,summary,source,event,ds,df,successes,failures,data,inputs,updated_at,extra)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,json_object('verified',?))`, r.Scope, item.Key, item.Version, item.Kind, item.Summary, item.Source, event, ds, df, item.Successes, item.Failures, string(item.Data), toJSON(item.Inputs), ms(item.UpdatedAt), verified)
	if err != nil {
		return item, false, internal(err)
	}
	if err = linkHunch(ctx, q, r.Scope, item); err != nil {
		return item, false, err
	}
	return item, false, nil
}

// Only the latest links participate in invalidation. Updating any input
// invalidates every reachable consumer. A path back to the just-written
// node violates graph integrity and rolls the whole transaction back.
func linkHunch(ctx context.Context, q queryer, scope string, item hunchItem) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM hunch_edges WHERE scope=? AND child=?`, scope, item.Key); err != nil {
		return internal(err)
	}
	for parent := range item.Inputs {
		if _, err := q.ExecContext(ctx, `INSERT INTO hunch_edges(scope,child,parent) VALUES(?,?,?)`, scope, item.Key, parent); err != nil {
			return internal(err)
		}
	}
	var scratchAt any
	if item.ExpiresAt != nil {
		scratchAt = ms(item.UpdatedAt)
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO hunch_heads(scope,key,version,extra) VALUES(?,?,?,json_object('scratch_at',?))
 ON CONFLICT(scope,key) DO UPDATE SET version=excluded.version,stale=0,extra=json_patch(hunch_heads.extra,excluded.extra)`, scope, item.Key, item.Version, scratchAt); err != nil {
		return internal(err)
	}
	if _, err := q.ExecContext(ctx, `WITH RECURSIVE descendants(k) AS (
 SELECT child FROM hunch_edges WHERE scope=? AND parent=?
 UNION SELECT child FROM hunch_edges JOIN descendants ON parent=k WHERE scope=?
 ) UPDATE hunch_heads SET stale=1 WHERE scope=? AND key IN descendants`, scope, item.Key, scope, scope); err != nil {
		return internal(err)
	}
	var cycle bool
	if err := q.QueryRowContext(ctx, `SELECT stale FROM hunch_heads WHERE scope=? AND key=?`, scope, item.Key).Scan(&cycle); err != nil {
		return internal(err)
	}
	if !policy.HunchInput(item.Version, item.Version, cycle) {
		return invalid("cyclic component dependency")
	}
	return nil
}
