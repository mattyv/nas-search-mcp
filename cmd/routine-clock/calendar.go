package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/googleevents"
	"github.com/mattyv/nas-search-mcp/internal/routine"
)

type listGoogle func(context.Context, string, string, time.Time, time.Time) ([]googleevents.Event, error)

func configureCalendar(s *routine.Store, demo bool, list listGoogle) {
	if demo {
		s.SetCalendar(sampleCalendar, true)
		return
	}
	token, id := os.Getenv("ROUTINE_GOOGLE_ACCESS_TOKEN"), os.Getenv("ROUTINE_GOOGLE_CALENDAR_ID")
	if token == "" || id == "" {
		return
	}
	s.SetCalendar(func(ctx context.Context, from, until time.Time) ([]routine.CalendarEvent, error) {
		return listEvents(ctx, list, token, id, from, until)
	}, false)
}

func listEvents(ctx context.Context, list listGoogle, token, id string, from, until time.Time) ([]routine.CalendarEvent, error) {
	source, err := list(ctx, token, id, from, until)
	if err != nil {
		return nil, err
	}
	events := make([]routine.CalendarEvent, 0, len(source))
	for _, event := range source {
		events = append(events, routine.CalendarEvent{Key: event.Key, Title: event.Title, Start: event.Start.UnixMilli(), End: event.End.UnixMilli(), AllDay: event.AllDay, Cancelled: event.Cancelled})
	}
	return events, nil
}

// Stop any outstanding provider request before closing the journal.
func watchCalendar(s *routine.Store) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		s.WatchCalendar(ctx, ticker.C)
	}()
	return sync.OnceFunc(func() { cancel(); <-done; s.Close() })
}

// Fictional source only. The preview uses the same review and save flow as the private service.
func sampleCalendar(_ context.Context, from, _ time.Time) ([]routine.CalendarEvent, error) {
	tomorrow := from.AddDate(0, 0, 1)
	practice := tomorrow.Add(7*time.Hour + 20*time.Minute)
	dayOff := tomorrow.AddDate(0, 0, 1)
	return []routine.CalendarEvent{
		example("Swimming lesson", practice, practice.Add(30*time.Minute), false),
		example("School closure", dayOff, dayOff.AddDate(0, 0, 1), true),
		example("Evening practice", dayOff.Add(17*time.Hour), dayOff.Add(18*time.Hour), false),
	}, nil
}

func example(title string, start, end time.Time, allDay bool) routine.CalendarEvent {
	key := sha256.Sum256([]byte(title + start.Format(time.RFC3339)))
	return routine.CalendarEvent{Key: fmt.Sprintf("%x", key), Title: title, Start: start.UnixMilli(), End: end.UnixMilli(), AllDay: allDay}
}
