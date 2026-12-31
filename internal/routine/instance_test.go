package routine

import (
	"context"
	"errors"
	"testing"
)

func TestSyncInstancePersistsWithJournal(t *testing.T) {
	f := setup(t)
	f.apply(command("breakfast", 0, "start"), "applied")
	id := readInstance(t, f.s)
	if err := f.s.Close(); err != nil {
		t.Fatal(err)
	}
	f.open()
	if readInstance(t, f.s) != id {
		t.Fatal("identity changed after restart")
	}
	if readInstance(t, setup(t).s) == id {
		t.Fatal("another database shared the identity")
	}
	if state := f.snapshot(); state.Revision != 1 || state.Current == nil || state.Current.Plan.Name != "Breakfast" {
		t.Fatalf("journal changed during initialization: %+v", state)
	}
}

func TestSyncInstanceParallelFirstUse(t *testing.T) {
	f := setup(t)
	first := f.s
	f.open()
	second := f.s
	start := make(chan struct{})
	type result struct {
		id  string
		err error
	}
	const pairs = 8
	results := make(chan result, 2*pairs)
	for range pairs {
		for _, store := range []*Store{first, second} {
			go func() {
				<-start
				id, err := store.SyncInstance(t.Context())
				results <- result{id, err}
			}()
		}
	}
	close(start)
	var agreed string
	for range 2 * pairs {
		got := <-results
		if got.err != nil || len(got.id) < 26 {
			t.Errorf("invalid result: %+v", got)
		}
		if agreed != "" && got.id != agreed {
			t.Errorf("concurrent callers got different IDs")
		}
		agreed = got.id
	}
}

func TestSyncInstanceStorageErrors(t *testing.T) {
	s := setup(t).s
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if id, err := s.SyncInstance(ctx); id != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled call gave %q, %v", id, err)
	}
	if _, err := s.db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatal(err)
	}
	if id, err := s.SyncInstance(t.Context()); id != "" || err == nil {
		t.Fatalf("read-only initialization gave %q, %v", id, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if id, err := s.SyncInstance(t.Context()); id != "" || err == nil {
		t.Fatalf("closed database gave %q, %v", id, err)
	}
}

func readInstance(t *testing.T, s *Store) string {
	t.Helper()
	id, err := s.SyncInstance(t.Context())
	if err != nil || len(id) < 26 {
		t.Fatalf("unexpected sync instance %q, %v", id, err)
	}
	return id
}
