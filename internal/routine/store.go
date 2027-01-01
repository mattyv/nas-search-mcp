// Package routine persists one household's local routine. Each journal entry
// contains the complete post-transition snapshot, so there is no second head
// pointer to update or recover after an interrupted write.
package routine

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	_ "github.com/mattn/go-sqlite3"
	"github.com/mattyv/nas-search-mcp/internal/aishk"
	"github.com/mattyv/nas-search-mcp/internal/hkcalendar"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

type Store struct {
	lastCalendarCheck atomic.Pointer[string]
	calendarSource    CalendarSource
	calendarConnected func() bool
	demoCalendar      bool
	fetchSchool       func(context.Context) (map[string]string, error)
	fetchHolidays     func(context.Context) (map[string]string, error)
	db                *sql.DB
	now               func() time.Time
}
type snapshot struct {
	Scheduled bool
	Following *Plan
	State
	Actors []string // Queue provenance in activation order.
}

func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil || path == "" {
		return nil, errors.New("routine database and clock required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	source := url.URL{Scheme: "file", Path: absolute, RawQuery: "_busy_timeout=5000&_txlock=immediate&_synchronous=FULL"}
	db, err := sql.Open("sqlite3", source.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(schema + ";" + plannerSchema + ";CREATE TABLE IF NOT EXISTS routine_vacuum_requests (command_id TEXT PRIMARY KEY)"); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, now: now, fetchHolidays: hkcalendar.Fetch, fetchSchool: aishk.Fetch}, nil
}
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Snapshot(ctx context.Context) (State, error) {
	r, err := s.transact(ctx, nil, false)
	return r.State, err
}
func (s *Store) Apply(ctx context.Context, c Command) (Result, error) {
	return s.transact(ctx, &c, false)
}

func (s *Store) Adjust(ctx context.Context, c Command) (Result, error) {
	return s.transact(ctx, &c, true)
}

// BEGIN IMMEDIATE serializes writers even across separate service instances.
// Read time only after the lock is acquired. A read can also consume expiry.
func (s *Store) transact(ctx context.Context, c *Command, adjust bool) (Result, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	head, err := load(ctx, tx, s.now().UnixMilli())
	if err != nil {
		return Result{}, err
	}
	if err = head.catchUp(ctx, tx); err != nil {
		return Result{}, err
	}
	if head.Current == nil {
		p, err := readPlanner(ctx, tx)
		if err != nil {
			return Result{}, err
		}
		if err = head.applySchedule(ctx, tx, p, false); err != nil {
			return Result{}, err
		}
	}
	r := Result{State: head.view()}
	if c != nil {
		if adjust {
			r, err = head.adjust(ctx, tx, *c)
		} else {
			r, err = head.submit(ctx, tx, *c)
		}
		if err != nil {
			return Result{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return Result{}, err
	}
	return r, nil
}

func (h *snapshot) catchUp(ctx context.Context, tx *sql.Tx) error {
	for h.Current != nil {
		end := h.Current.Ends
		switch policy.ExpiryAction(h.Now, end, len(h.Queue) > 0) {
		case 0:
			return nil
		case 1:
			h.Current = nil
		case 2:
			h.Current = begin(h.Queue[0], h.Actors[0], end)
			h.Queue = h.Queue[1:]
			h.Actors = h.Actors[1:]
		default:
			return errors.New("unknown routine expiry")
		}
		h.Scheduled = false
		h.Following = nil
		if err := h.append(ctx, tx, nil); err != nil {
			return err
		}
	}
	return nil
}

func (h *snapshot) submit(ctx context.Context, tx *sql.Tx, c Command) (Result, error) {
	r := Result{State: h.view(), Status: "invalid"}
	if !validWireFields(c) {
		return r, nil
	}
	prior, revision, err := lookup(ctx, tx, c)
	if err != nil {
		return Result{}, err
	}
	r.Status = policy.RoutineWrite(c.Expected, h.Revision, h.Current != nil, c.Choice, revision != 0, prior == c)
	switch r.Status {
	case "replay":
		r.AppliedRevision = revision
	case "applied":
		staged := *h
		staged.Queue = append([]Plan(nil), h.Queue...)
		staged.Actors = append([]string(nil), h.Actors...)
		if !staged.stage(c) {
			r.Status = "invalid"
			return r, nil
		}
		if policy.ProtectPlannedSteps(c.Device) {
			p, readErr := readPlanner(ctx, tx)
			if readErr != nil {
				return Result{}, readErr
			}
			overlap, checkErr := staged.overlapsSchedule(p, h.Scheduled)
			if checkErr != nil {
				return Result{}, checkErr
			}
			if overlap {
				r.Status = "overlap"
				return r, nil
			}
		}
		*h = staged
		if err = h.append(ctx, tx, &c); err != nil {
			return Result{}, err
		}
		r.State = h.view()
		r.AppliedRevision = h.Revision
	}
	return r, nil
}

func (h *snapshot) stage(c Command) bool {
	if c.Choice == "queue" {
		if !policy.RoutineQueueFits(len(h.Queue) + 1) {
			return false
		}
		h.Queue = append(h.Queue, c.Plan)
		h.Actors = append(h.Actors, c.Actor)
	} else {
		h.Scheduled = false
		h.Following = nil
		h.Current = begin(c.Plan, c.Actor, h.Now)
	}
	return h.queueValid()
}

func begin(p Plan, actor string, start int64) *Activity {
	return &Activity{Plan: p, Actor: actor, Started: start, Ends: policy.RoutineEnd(start, p.Duration, p.Deadline)}
}

func validWireFields(c Command) bool {
	return field(c.ID, 128) && field(c.Device, 128) && field(c.Actor, 320) && field(c.Plan.Name, 192) && utf8.RuneCountInString(c.Plan.Name) <= 48
}
func field(s string, limit int) bool {
	return len(s) > 0 && len(s) <= limit && strings.TrimSpace(s) == s && utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// ClaimVacuum stores only request IDs, separate from timer revisions.
func (s *Store) ClaimVacuum(ctx context.Context, id string) (bool, error) {
	r, err := s.db.ExecContext(ctx, "INSERT INTO routine_vacuum_requests(command_id) VALUES(?) ON CONFLICT(command_id) DO NOTHING", id)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}
