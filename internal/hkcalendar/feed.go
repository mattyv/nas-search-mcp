// Package hkcalendar reads the English public holiday dataset published by 1823.
// It converts the wire format to civil dates. The planner owns all scheduling.
package hkcalendar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const feedURL = "https://www.1823.gov.hk/common/ical/en.json"
const maxBytes = 256 << 10

// Fetch returns the full validated feed or no entries. Its dates never pass
// through the local machine's time zone.
func Fetch(ctx context.Context) (map[string]string, error) {
	return fetch(ctx, http.DefaultTransport)
}

func fetch(ctx context.Context, transport http.RoundTripper) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	client := http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("1823 returned HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	return decode(body)
}

// The official JSON document starts with an optional UTF-8 BOM and contains
// one calendar. Unknown metadata does not affect event dates.
type calendar struct {
	Zone   string  `json:"x-wr-timezone"`
	Events []event `json:"vevent"`
}

type event struct {
	Start   []json.RawMessage `json:"dtstart"`
	End     []json.RawMessage `json:"dtend"`
	Summary string            `json:"summary"`
}

func decode(data []byte) (map[string]string, error) {
	if len(data) > maxBytes || !utf8.Valid(data) {
		return nil, errors.New("invalid 1823 response size or encoding")
	}
	var feed struct {
		Calendars []calendar `json:"vcalendar"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(data, []byte("\ufeff")), &feed); err != nil {
		return nil, err
	}
	if len(feed.Calendars) != 1 {
		return nil, errors.New("expected one 1823 calendar")
	}
	cal := feed.Calendars[0]
	if cal.Zone != "Asia/Hong_Kong" || len(cal.Events) == 0 {
		return nil, errors.New("invalid or empty 1823 calendar")
	}
	days := make(map[string]string, len(cal.Events))
	for _, e := range cal.Events {
		day, name, ok := e.holiday()
		if !ok || days[day] != "" {
			return nil, errors.New("invalid or duplicate 1823 holiday")
		}
		days[day] = name
	}
	return days, nil
}

func (e event) holiday() (string, string, bool) {
	start, startOK := civilDate(e.Start)
	end, endOK := civilDate(e.End)
	label := strings.TrimSpace(e.Summary)
	valid := startOK && endOK && end.Equal(start.AddDate(0, 0, 1)) && label != ""
	return start.Format(time.DateOnly), label, valid
}

// 1823 encodes a date as ["YYYYMMDD", {"value":"DATE"}].
func civilDate(field []json.RawMessage) (time.Time, bool) {
	var date string
	var meta struct {
		Value string `json:"value"`
	}
	if len(field) != 2 || json.Unmarshal(field[0], &date) != nil || json.Unmarshal(field[1], &meta) != nil || meta.Value != "DATE" {
		return time.Time{}, false
	}
	day, err := time.Parse("20060102", date)
	return day, err == nil
}
