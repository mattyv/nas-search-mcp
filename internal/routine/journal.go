package routine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

const schema = `CREATE TABLE IF NOT EXISTS routine_events (
 revision INTEGER PRIMARY KEY CHECK (revision>0),
 recorded_ms INTEGER NOT NULL,
 actor TEXT, device TEXT, command_id TEXT, request BLOB,
 snapshot BLOB NOT NULL,
 UNIQUE(actor,device,command_id)
)`

func load(ctx context.Context, tx *sql.Tx, now int64) (snapshot, error) {
	var h snapshot
	var data []byte
	var revision int64
	err := tx.QueryRowContext(ctx, "SELECT revision,snapshot FROM routine_events ORDER BY revision DESC LIMIT 1").Scan(&revision, &data)
	if err == nil {
		if err = json.Unmarshal(data, &h); err != nil {
			return snapshot{}, err
		}
		if revision != h.Revision || len(h.Queue) != len(h.Actors) {
			return snapshot{}, errors.New("invalid routine journal head")
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return snapshot{}, err
	}
	h.Now = now
	return h, nil
}

func lookup(ctx context.Context, tx *sql.Tx, c Command) (Command, int64, error) {
	var data []byte
	var prior Command
	var revision int64
	err := tx.QueryRowContext(ctx, `SELECT revision,request FROM routine_events
 WHERE actor=? AND device=? AND command_id=?`, c.Actor, c.Device, c.ID).Scan(&revision, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return Command{}, 0, nil
	}
	if err != nil {
		return Command{}, 0, err
	}
	err = json.Unmarshal(data, &prior)
	return prior, revision, err
}

func (h *snapshot) append(ctx context.Context, tx *sql.Tx, c *Command) error {
	h.Revision++
	data, err := json.Marshal(h)
	if err != nil {
		return err
	}
	var actor, device, id, request any
	if c != nil {
		actor, device, id = c.Actor, c.Device, c.ID
		request, err = json.Marshal(c)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO routine_events
 (revision,recorded_ms,actor,device,command_id,request,snapshot) VALUES (?,?,?,?,?,?,?)`,
		h.Revision, h.Now, actor, device, id, request, data)
	return err
}
