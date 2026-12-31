package routine

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
)

// SyncInstance identifies the database across restarts, independently of
// journal revisions. It is public sync metadata, not an authentication token.
func (s *Store) SyncInstance(ctx context.Context) (string, error) {
	if _, err := s.db.ExecContext(ctx, instanceSchema); err != nil {
		return "", err
	}
	id, err := s.savedInstance(ctx)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	// A concurrent writer may win the first insert. Return the stored ID in either case.
	if _, err := s.db.ExecContext(ctx, insertInstance, rand.Text()); err != nil {
		return "", err
	}
	return s.savedInstance(ctx)
}

// The singleton key lets SQLite arbitrate first use across independent connections.
const instanceSchema = `CREATE TABLE IF NOT EXISTS routine_sync_instance (
 singleton INTEGER PRIMARY KEY CHECK (singleton = 1),
 id TEXT NOT NULL CHECK (length(id) >= 26)
)`

const insertInstance = `INSERT INTO routine_sync_instance (singleton,id)
 VALUES (1,?) ON CONFLICT(singleton) DO NOTHING`

func (s *Store) savedInstance(ctx context.Context) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM routine_sync_instance WHERE singleton = 1").Scan(&id)
	return id, err
}
