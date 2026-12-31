// Package googleevents reads a seven-day Hong Kong calendar window.
// It supplies candidate events. The caller owns selection and scheduling.
package googleevents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

// Event preserves Google's exclusive end and omits the original calendar and event IDs.
// A cancellation carries only the scoped key and Cancelled flag.
type Event struct {
	Key, Title        string
	Start, End        time.Time
	AllDay, Cancelled bool
}

// List uses a read-only OAuth access token and returns all pages or no events.
func List(ctx context.Context, token, calendar string, from, until time.Time) ([]Event, error) {
	return list(ctx, token, calendar, from, until, http.DefaultTransport)
}

const (
	endpoint  = "https://www.googleapis.com/calendar/v3/calendars/"
	hkZone    = "Asia/Hong_Kong"
	fields    = "nextPageToken,items(id,status,summary,start(date,dateTime),end(date,dateTime))"
	pageSize  = 250
	pageLimit = 8
	pageBytes = 1 << 20
)

var (
	ErrUnauthorized = errors.New("calendar token expired")
	errRequest      = errors.New("invalid calendar request")
	errFetch        = errors.New("calendar request failed")
	errPage         = errors.New("invalid or incomplete calendar response")
)

func list(ctx context.Context, token, calendar string, from, until time.Time, transport http.RoundTripper) ([]Event, error) {
	zone, err := time.LoadLocation(hkZone)
	if err != nil || !validRequest(token, calendar, from, until, zone) {
		return nil, errRequest
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	query := parameters(from.In(zone), until.In(zone))
	result := []Event{}
	keys := map[string]bool{}
	seenPages := map[string]bool{}
	for range pageLimit {
		page, err := fetch(ctx, &client, token, calendar, query)
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if item.Status != "confirmed" && item.Status != "cancelled" {
				continue
			}
			event, err := item.decode(calendar, zone)
			if err != nil || keys[event.Key] {
				return nil, errPage
			}
			keys[event.Key] = true
			result = append(result, event)
		}
		if page.Next == "" {
			return result, nil
		}
		if seenPages[page.Next] || len(page.Next) > 8192 {
			return nil, errPage
		}
		seenPages[page.Next] = true
		query.Set("pageToken", page.Next)
	}
	return nil, errPage
}

func validRequest(token, calendar string, from, until time.Time, zone *time.Location) bool {
	if strings.TrimSpace(token) == "" || strings.ContainsAny(token, " \t\r\n\x00") {
		return false
	}
	if strings.TrimSpace(calendar) == "" || calendar == "." || calendar == ".." || strings.ContainsAny(calendar, "/\\\x00\r\n") {
		return false
	}
	start := from.In(zone)
	midnight := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, zone)
	return start.Equal(midnight) && until.Equal(midnight.AddDate(0, 0, 7))
}

func parameters(from, until time.Time) url.Values {
	return url.Values{
		"singleEvents": {"true"}, "showDeleted": {"true"}, "orderBy": {"startTime"},
		"timeMin": {from.Format(time.RFC3339)}, "timeMax": {until.Format(time.RFC3339)},
		"timeZone": {hkZone}, "fields": {fields}, "maxResults": {strconv.Itoa(pageSize)},
	}
}

type eventPage struct {
	Items []wireEvent `json:"items"`
	Next  string      `json:"nextPageToken"`
}

type wireEvent struct {
	ID, Status, Summary string
	Start, End          eventTime
}

type eventTime struct{ Date, DateTime string }

// Do not return transport, URL or decoding errors containing account data.
func fetch(ctx context.Context, client *http.Client, token, calendar string, query url.Values) (eventPage, error) {
	target := endpoint + url.PathEscape(calendar) + "/events?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return eventPage{}, errRequest
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return eventPage{}, errFetch
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return eventPage{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return eventPage{}, errFetch
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, pageBytes+1))
	if err != nil || len(body) > pageBytes || !utf8.Valid(body) {
		return eventPage{}, errPage
	}
	var page eventPage
	if json.Unmarshal(body, &page) != nil || page.Items == nil || len(page.Items) > pageSize {
		return eventPage{}, errPage
	}
	return page, nil
}

func (item wireEvent) decode(calendar string, zone *time.Location) (Event, error) {
	if strings.TrimSpace(item.ID) == "" || strings.ContainsRune(item.ID, '\x00') {
		return Event{}, errPage
	}
	digest := sha256.Sum256([]byte(calendar + "\x00" + item.ID))
	key := hex.EncodeToString(digest[:])
	if item.Status == "cancelled" {
		return Event{Key: key, Cancelled: true}, nil
	}
	start, day, startErr := item.Start.parse(zone)
	end, endDay, endErr := item.End.parse(zone)
	if startErr != nil || endErr != nil || day != endDay || !end.After(start) {
		return Event{}, errPage
	}
	return Event{Key: key, Title: item.Summary, Start: start, End: end, AllDay: day}, nil
}

func (v eventTime) parse(zone *time.Location) (time.Time, bool, error) {
	if v.Date != "" && v.DateTime == "" {
		date, err := time.ParseInLocation(time.DateOnly, v.Date, zone)
		return date, true, err
	}
	if v.Date == "" && v.DateTime != "" {
		instant, err := time.Parse(time.RFC3339, v.DateTime)
		return instant.In(zone), false, err
	}
	return time.Time{}, false, errPage
}
