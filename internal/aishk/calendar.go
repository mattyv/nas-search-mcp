// Package aishk checks the school's published documents against the versions
// reviewed for this preview. The PDF grid uses colours to mark no-class days.
package aishk

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const origin = "https://www.aishk.edu.hk"
const calendar = "/about-aishk/calendar"
const maxSize = 1 << 20

type source struct{ path, digest string }

var reviewed = []source{
	{"/userfiles/aishkmvc/01-About-AISHK/2026%20School%20Calendar%20%20(1)%20(1).pdf", "f2c1f390c4a5214c0aaba16a45d427f28c1ffb6adc4c6ec0fffdc7f42aeeec43"},
	{"/userfiles/aishkmvc/01-About-AISHK/2027%20School%20Calendar%20revised.pdf", "a0cb65af9f01691ceb0c262eba22bfffc6b8ee7366ef23d8e344bb738cb43c86"},
}

func Fetch(ctx context.Context) (map[string]string, error) {
	return fetch(ctx, http.DefaultTransport, reviewed)
}

func fetch(ctx context.Context, t http.RoundTripper, sources []source) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client := &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	page, err := download(ctx, client, calendar)
	if err != nil {
		return nil, err
	}
	for _, src := range sources {
		if err := src.verify(ctx, client, page); err != nil {
			return nil, err
		}
	}
	return reviewedDays(), nil
}

// Only fixed school URLs are requested. Never follow links supplied by HTML.
func (s source) verify(ctx context.Context, c *http.Client, page []byte) error {
	if !bytes.Contains(page, []byte(`href="`+s.path+`"`)) {
		return errors.New("school calendar link changed")
	}
	body, err := download(ctx, c, s.path)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(body)) != s.digest {
		return errors.New("school calendar needs review")
	}
	return nil
}
func download(ctx context.Context, c *http.Client, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+path, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("school calendar HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil || len(body) > maxSize {
		return nil, errors.New("invalid school calendar response")
	}
	return body, nil
}

// Inclusive civil dates transcribed from the school grids. General pupil
// return dates exclude year-specific orientation. Public holidays use 1823.
type closure struct{ first, last, label string }

var closures = []closure{
	{"2026-01-01", "2026-01-18", "Year-end break"},
	{"2026-01-19", "2026-01-21", "Staff development"},
	{"2026-02-16", "2026-02-20", "Lunar New Year break"},
	{"2026-04-03", "2026-04-19", "Term break"},
	{"2026-04-20", "2026-04-21", "Staff development"},
	{"2026-06-27", "2026-07-26", "Mid-year break"},
	{"2026-09-26", "2026-10-11", "Term break"},
	{"2026-10-20", "2026-10-20", "Staff development"},
	{"2026-12-18", "2027-01-19", "Year-end break"},
	{"2027-01-20", "2027-01-22", "Staff development"},
	{"2027-01-23", "2027-01-24", "Year-end break"},
	{"2027-02-05", "2027-02-10", "Lunar New Year break"},
	{"2027-04-03", "2027-04-18", "Term break"},
	{"2027-04-19", "2027-04-19", "Staff development"},
	{"2027-06-26", "2027-07-25", "Mid-year break"},
	{"2027-07-26", "2027-07-26", "Staff development"},
	{"2027-09-25", "2027-10-10", "Term break"},
	{"2027-12-16", "2027-12-31", "Year-end break"},
}

func reviewedDays() map[string]string {
	days := make(map[string]string)
	for _, period := range closures {
		start, e1 := time.Parse(time.DateOnly, period.first)
		end, e2 := time.Parse(time.DateOnly, period.last)
		if e1 != nil || e2 != nil || end.Before(start) {
			return nil
		}
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			days[d.Format(time.DateOnly)] = period.label
		}
	}
	return days
}
