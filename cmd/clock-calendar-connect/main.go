// clock-calendar-connect authorizes a desktop Google OAuth client and sends its refresh token to the clock.
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/oauth2"
)

const (
	googleAuthorize      = "https://accounts.google.com/o/oauth2/v2/auth"
	googleToken          = "https://oauth2.googleapis.com/token"
	calendarScope        = "https://www.googleapis.com/auth/calendar.events.readonly"
	authorizationTimeout = 5 * time.Minute
)

type desktopCredentials struct {
	Installed struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	} `json:"installed"`
}
type settings struct{ clientFile, origin, calendar string }

func main() {
	var s settings
	flag.StringVar(&s.clientFile, "client", "", "Path to Google desktop OAuth client JSON")
	flag.StringVar(&s.origin, "origin", "", "NAS clock origin (https://HOST.ts.net:8445)")
	flag.StringVar(&s.calendar, "calendar", "", "Explicit Google calendar ID")
	flag.Parse()
	if err := run(s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Google Calendar connected.")
}

func run(s settings) error {
	if err := validateSettings(s); err != nil {
		return err
	}
	credentials, err := readCredentials(s.clientFile)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), authorizationTimeout)
	defer cancel()
	token, err := authorize(ctx, credentials)
	if err != nil {
		return err
	}
	return connectClock(ctx, httpClient(), s, credentials, token.RefreshToken)
}

func validateSettings(s settings) error {
	if s.clientFile == "" {
		return errors.New("provide --client with a desktop OAuth JSON file")
	}
	if err := validateOrigin(s.origin); err != nil {
		return err
	}
	if strings.TrimSpace(s.calendar) != s.calendar || s.calendar == "" || strings.EqualFold(s.calendar, "primary") {
		return errors.New("provide an explicit Google calendar ID with --calendar")
	}
	return nil
}

// URL and credential parsing form the wire-format boundary.
func validateOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "8445" || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return errors.New("--origin must be an HTTPS ts.net origin on port 8445")
	}
	host := strings.ToLower(u.Hostname())
	if !strings.HasSuffix(host, ".ts.net") || len(strings.Split(host, ".")) < 4 {
		return errors.New("--origin must be an HTTPS ts.net origin on port 8445")
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return errors.New("invalid --origin hostname")
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return errors.New("invalid --origin hostname")
			}
		}
	}
	return nil
}

func readCredentials(path string) (desktopCredentials, error) {
	var c desktopCredentials
	data, err := os.ReadFile(path)
	if err != nil {
		return c, errors.New("cannot read desktop OAuth client file")
	}
	if json.Unmarshal(data, &c) != nil || c.Installed.ClientID == "" || c.Installed.ClientSecret == "" {
		return c, errors.New("invalid desktop OAuth client file")
	}
	return c, nil
}

func authorize(ctx context.Context, c desktopCredentials) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("cannot start local authorization callback")
	}
	defer listener.Close()
	state, err := randomState()
	if err != nil {
		return nil, errors.New("cannot create authorization state")
	}
	verifier := oauth2.GenerateVerifier()
	cfg := oauth2.Config{ClientID: c.Installed.ClientID, ClientSecret: c.Installed.ClientSecret, Endpoint: oauth2.Endpoint{AuthURL: googleAuthorize, TokenURL: googleToken, AuthStyle: oauth2.AuthStyleInParams}, RedirectURL: "http://" + listener.Addr().String() + "/callback", Scopes: []string{calendarScope}}
	codes := make(chan string, 1)
	server := &http.Server{Handler: callbackHandler(state, codes), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()
	authURL := cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"), oauth2.S256ChallengeOption(verifier))
	if err := exec.CommandContext(ctx, "open", authURL).Run(); err != nil {
		return nil, errors.New("cannot open the browser")
	}
	select {
	case code := <-codes:
		if code == "" {
			return nil, errors.New("Google authorization was declined")
		}
		ctx = context.WithValue(ctx, oauth2.HTTPClient, httpClient())
		return exchangeCode(ctx, cfg, code, verifier)
	case <-ctx.Done():
		return nil, errors.New("Google authorization timed out or was cancelled")
	}
}

func exchangeCode(ctx context.Context, cfg oauth2.Config, code, verifier string) (*oauth2.Token, error) {
	token, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, errors.New("Google authorization failed")
	}
	if scope, _ := token.Extra("scope").(string); scope != calendarScope {
		return nil, errors.New("Google did not confirm read-only calendar events access")
	}
	if token.RefreshToken == "" {
		return nil, errors.New("Google did not return a refresh token; retry and grant consent")
	}
	return token, nil
}

func randomState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func callbackHandler(state string, codes chan<- string) http.Handler {
	var used atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || r.Method != http.MethodGet || r.URL.Path != "/callback" || len(q["state"]) != 1 || subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			http.Error(w, "Invalid authorization response", http.StatusBadRequest)
			return
		}
		code := q.Get("code")
		success := len(q["code"]) == 1 && code != "" && !q.Has("error")
		denied := len(q["error"]) == 1 && q.Get("error") != "" && !q.Has("code")
		if !success && !denied {
			http.Error(w, "Invalid authorization response", http.StatusBadRequest)
			return
		}
		if !used.CompareAndSwap(false, true) {
			http.Error(w, "Authorization already received", http.StatusConflict)
			return
		}
		if denied {
			fmt.Fprint(w, "Access declined. You may close this window.")
		} else {
			fmt.Fprint(w, "Authorization received. Return to Terminal to check the result.")
		}
		_ = http.NewResponseController(w).Flush()
		codes <- code
	})
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func connectClock(ctx context.Context, client *http.Client, s settings, c desktopCredentials, refreshToken string) error {
	form := url.Values{"action": {"connect"}, "client_id": {c.Installed.ClientID}, "client_secret": {c.Installed.ClientSecret}, "refresh_token": {refreshToken}, "calendar_id": {s.calendar}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.origin+"/calendar/google", strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("cannot prepare clock connection")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", s.origin)
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("cannot connect to the clock")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return errors.New("clock rejected the calendar connection")
	}
	return nil
}
