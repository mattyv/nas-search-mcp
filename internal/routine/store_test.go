package routine

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

type fixture struct {
	t    *testing.T
	path string
	now  int64
	s    *Store
}

func setup(t *testing.T) *fixture {
	f := &fixture{t: t, path: filepath.Join(t.TempDir(), "family clock.db"), now: 1000000}
	f.open()
	return f
}
func (f *fixture) open() {
	s, err := Open(f.path, func() time.Time { return time.UnixMilli(f.now) })
	if err != nil {
		f.t.Fatal(err)
	}
	f.s = s
	f.t.Cleanup(func() { s.Close() })
}
func command(id string, expected int64, choice string) Command {
	return Command{ID: id, Actor: "A", Device: "phone", Choice: choice, Expected: expected, Plan: Plan{Name: "Breakfast", Duration: 60000}}
}
func (f *fixture) apply(c Command, want string) State {
	f.t.Helper()
	r, err := f.s.Apply(context.Background(), c)
	if err != nil || r.Status != want {
		f.t.Fatalf("got %+v, %v; want %s", r, err, want)
	}
	return r.State
}
func (f *fixture) snapshot() State {
	state, err := f.s.Snapshot(context.Background())
	if err != nil {
		f.t.Fatal(err)
	}
	return state
}
func TestDepartureConflictAndStaleConfirmation(t *testing.T) {
	f := setup(t)
	departure := command("1", 0, "start")
	departure.Plan = Plan{Name: "Leave home", Deadline: f.now + 180000}
	f.apply(departure, "applied")
	play := command("2", 1, "start")
	play.Actor = "B"
	play.Plan.Name = "Playtime"
	current := f.apply(play, "conflict").Current
	if current == nil || current.Actor != "A" || current.Plan.Name != "Leave home" || current.Ends != departure.Plan.Deadline || current.Started != f.now {
		t.Fatal(current)
	}
	f.apply(command("3", 1, "queue"), "applied")
	play.Choice = "replace"
	f.apply(play, "stale")
	play.Expected = 2
	state := f.apply(play, "applied")
	if state.Revision != 3 || state.Current.Actor != "B" || len(state.Queue) != 1 {
		t.Fatal(state)
	}
}
func TestRetryAfterRestartAndExpiry(t *testing.T) {
	f := setup(t)
	f.apply(command("1", 0, "start"), "applied")
	q := command("2", 1, "queue")
	q.Actor = "B"
	q.Plan = Plan{Name: "Brush teeth", Duration: 120000}
	f.apply(q, "applied")
	f.s.Close()
	f.open()
	state := f.apply(q, "replay")
	if state.Revision != 2 || len(state.Queue) != 1 {
		t.Fatal(state)
	}
	changed := q
	changed.Plan.Duration++
	f.apply(changed, "reused")
	f.now += 61000
	active := f.snapshot()
	if active.Revision != 3 || active.Current.Actor != "B" || active.Current.Ends != f.now+119000 {
		t.Fatal(active)
	}
	f.now += 120000
	idle := f.apply(q, "replay")
	if idle.Current != nil || idle.Revision != 4 || f.snapshot().Revision != 4 {
		t.Fatal(idle)
	}
}
func TestConcurrentParents(t *testing.T) {
	f := setup(t)
	first := f.s
	f.open()
	results := make(chan string, 2)
	for i, store := range []*Store{first, f.s} {
		c := command("same", 0, "start")
		c.Actor = []string{"A", "B"}[i]
		go func() {
			r, err := store.Apply(context.Background(), c)
			if err != nil {
				t.Error(err)
			}
			results <- r.Status
		}()
	}
	counts := map[string]int{}
	counts[<-results]++
	counts[<-results]++
	if counts["applied"] != 1 || counts["stale"] != 1 || f.snapshot().Revision != 1 {
		t.Fatal(counts)
	}
}
func TestQueueDeadlineAndIdentity(t *testing.T) {
	f := setup(t)
	bad := command("1", 0, "start")
	bad.Device = ""
	f.apply(bad, "invalid")
	f.apply(command("1", 0, "start"), "applied")
	next := command("2", 1, "queue")
	next.Plan = Plan{Name: "Leave", Deadline: f.now + 50000}
	f.apply(next, "invalid")
	next.Plan.Deadline = f.now + 90000
	f.apply(next, "applied")
	over := command("3", 2, "replace")
	over.Plan.Duration = 120000
	f.apply(over, "invalid")
	if f.snapshot().Revision != 2 {
		t.Fatal("invalid change persisted")
	}
}
func TestRollbackOnFailedAppend(t *testing.T) {
	f := setup(t)
	c := command("1", 0, "start")
	f.apply(c, "applied")
	_, err := f.s.db.Exec("CREATE TRIGGER abort_write BEFORE INSERT ON routine_events BEGIN SELECT RAISE(ABORT,'full'); END")
	if err != nil {
		t.Fatal(err)
	}
	q := command("2", 1, "queue")
	if _, err = f.s.Apply(context.Background(), q); err == nil {
		t.Fatal("lost storage error")
	}
	if f.snapshot().Revision != 1 {
		t.Fatal("partial write")
	}
	if _, err = f.s.db.Exec("DROP TRIGGER abort_write"); err != nil {
		t.Fatal(err)
	}
	f.apply(q, "applied")
}

func TestOriginalReceiptWithNewerSnapshot(t *testing.T) {
	f := setup(t)
	first := command("first", 0, "start")
	f.apply(first, "applied")
	f.apply(command("second", 1, "queue"), "applied")
	result, err := f.s.Apply(context.Background(), first)
	if err != nil || result.AppliedRevision != 1 || result.State.Revision != 2 || result.Status != "replay" {
		t.Fatal(result, err)
	}
}
