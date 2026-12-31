package main

import (
	"context"
	"golang.org/x/oauth2"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestValidateOrigin(t *testing.T) {
	for _, origin := range []string{"https://clock.tailnet.ts.net:8445", "https://my-nas.example.ts.net:8445"} {
		if err := validateOrigin(origin); err != nil {
			t.Errorf("valid origin %q: %v", origin, err)
		}
	}
	for _, origin := range []string{"http://clock.tailnet.ts.net:8445", "https://clock.tailnet.ts.net", "https://evilts.net:8445", "https://clock.tailnet.ts.net:8445/path", "https://user@clock.tailnet.ts.net:8445", "https://clock.tailnet.ts.net:8445?x=1"} {
		if err := validateOrigin(origin); err == nil {
			t.Errorf("accepted invalid origin %q", origin)
		}
	}
}

func TestCallbackRejectsReplay(t *testing.T) {
	codes := make(chan string, 1)
	handler := callbackHandler("expected", codes)
	request := httptest.NewRequest("GET", "http://127.0.0.1/callback?state=expected&code=first", nil)
	first := httptest.NewRecorder()
	handler.ServeHTTP(first, request)
	if first.Code != http.StatusOK {
		t.Fatalf("first callback status = %d", first.Code)
	}
	<-codes
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, request)
	if second.Code != http.StatusConflict {
		t.Fatalf("replayed callback status = %d", second.Code)
	}
}

func TestConnectClockSendsOnlyExpectedForm(t *testing.T) {
	var captured *http.Request
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		captured = r
		return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})}
	var credentials desktopCredentials
	credentials.Installed.ClientID = "client"
	credentials.Installed.ClientSecret = "secret"
	s := settings{origin: "https://clock.tailnet.ts.net:8445", calendar: "calendar-id"}
	if err := connectClock(context.Background(), client, s, credentials, "refresh"); err != nil {
		t.Fatal(err)
	}
	if captured.Method != "POST" || captured.URL.String() != s.origin+"/calendar/google" || captured.Header.Get("Origin") != s.origin {
		t.Fatal("incorrect request destination or origin")
	}
	if err := captured.ParseForm(); err != nil {
		t.Fatal(err)
	}
	expected := url.Values{"action": {"connect"}, "client_id": {"client"}, "client_secret": {"secret"}, "refresh_token": {"refresh"}, "calendar_id": {"calendar-id"}}
	if !reflect.DeepEqual(captured.PostForm, expected) {
		t.Fatal("unexpected connection form")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConsentBoundary(t *testing.T) {
	for _, query := range []string{"code=a&code=b", "state=again&code=b", "error=denied&code=a"} {
		codes := make(chan string, 1)
		w := httptest.NewRecorder()
		callbackHandler("ok", codes).ServeHTTP(w, httptest.NewRequest("GET", "/callback?state=ok&"+query, nil))
		if w.Code != 400 || len(codes) != 0 {
			t.Errorf("accepted ambiguous response %s", query)
		}
	}
	codes := make(chan string, 1)
	w := httptest.NewRecorder()
	callbackHandler("ok", codes).ServeHTTP(w, httptest.NewRequest("GET", "/callback?state=ok&error=access_denied", nil))
	if len(codes) != 1 || <-codes != "" {
		t.Error("denial left helper waiting")
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("cacheable callback")
	}
}

func TestOnlyReadOnlyConsent(t *testing.T) {
	for _, scope := range []string{calendarScope, calendarScope + " other", ""} {
		client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"access_token":"test","refresh_token":"test","scope":"` + scope + `"}`))}, nil
		})}
		ctx := context.WithValue(context.Background(), oauth2.HTTPClient, client)
		_, err := exchangeCode(ctx, oauth2.Config{Endpoint: oauth2.Endpoint{TokenURL: googleToken}}, "test", "test")
		if (err == nil) != (scope == calendarScope) {
			t.Errorf("unexpected acceptance for %q", scope)
		}
	}
}
