package main

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/googleevents"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/mattyv/nas-search-mcp/internal/routineweb"
)

type calendarLink struct {
	connection *googleevents.Connection
	now        func() time.Time
}

func privateCalendar(store *routine.Store, path string, now func() time.Time) routineweb.GoogleLink {
	if os.Getenv("ROUTINE_GOOGLE_ACCESS_TOKEN") != "" || os.Getenv("ROUTINE_GOOGLE_CALENDAR_ID") != "" {
		configureCalendar(store, false, googleevents.List)
		return nil
	}
	link := &calendarLink{googleevents.NewConnection(path + ".google"), now}
	store.SetManagedCalendar(link.events, link.connection.Enabled)
	return link
}

func (l *calendarLink) LinkGoogle(ctx context.Context, id, secret, refresh, calendar string) error {
	grant := googleevents.Grant{ClientID: id, ClientSecret: secret, RefreshToken: refresh, CalendarID: calendar}
	return l.connection.ConnectChecked(ctx, grant, l.checkAccess)
}

func (l *calendarLink) checkAccess(ctx context.Context, token, id string) error {
	local := l.now().In(time.FixedZone("HKT", 8*3600))
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())
	_, err := googleevents.List(ctx, token, id, start, start.AddDate(0, 0, 7))
	return err
}

func (l *calendarLink) UnlinkGoogle() error { return l.connection.Disconnect() }

func (l *calendarLink) events(ctx context.Context, from, until time.Time) ([]routine.CalendarEvent, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	token, id, err := l.connection.Credentials(ctx)
	if err != nil {
		return nil, err
	}
	events, err := listEvents(ctx, googleevents.List, token, id, from, until)
	if !errors.Is(err, googleevents.ErrUnauthorized) {
		return events, err
	}
	l.connection.Invalidate(token)
	token, id, err = l.connection.Credentials(ctx)
	if err != nil {
		return nil, err
	}
	return listEvents(ctx, googleevents.List, token, id, from, until)
}
