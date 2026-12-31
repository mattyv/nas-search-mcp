package oauth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestClockPlannerConsentDisclosure(t *testing.T) {
	s := testServer(t)
	s.cfg.ClockPlanner = true
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/authorize?"+authorizeValues(s).Encode(), nil))
	if !strings.Contains(w.Body.String(), "read and edit family clock schedules") {
		t.Fatalf("planner permission missing from consent: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "read, start, extend, and cancel live family clock timers") {
		t.Fatalf("timer permission missing from consent: %s", w.Body.String())
	}
}

func TestClockPlannerGrantFamilyConsent(t *testing.T) {
	s := testServer(t)
	s.cfg.ClockPlanner = true
	values := authorizeValues(s)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/authorize?"+values.Encode(), nil))
	cookie := w.Result().Cookies()[0]
	form := url.Values{"session": {cookie.Value}, "password": {"correct horse battery staple"}, "consent": {"allow"}}
	req := httptest.NewRequest("POST", "/authorize", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookie)
	w = httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != 303 {
		t.Fatalf("consent: %d %s", w.Code, w.Body.String())
	}
	callback, err := url.Parse(w.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	grant, status, failure := s.exchange(s.cfg.ClientID, url.Values{"grant_type": {"authorization_code"}, "code": {callback.Query().Get("code")}, "code_verifier": {strings.Repeat("a", 43)}, "redirect_uri": {values.Get("redirect_uri")}, "resource": {s.resource()}})
	if status != 200 {
		t.Fatalf("exchange: %d %s", status, failure)
	}
	allowed := func(token string) (bool, bool) {
		t.Helper()
		planner, timers := false, false
		handler := s.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			planner = ClockPlannerAllowed(r.Context())
			timers = ClockTimersAllowed(r.Context())
		}))
		req := httptest.NewRequest("POST", "/mcp", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != 200 {
			t.Fatalf("bearer rejected: %d", response.Code)
		}
		return planner, timers
	}
	if planner, timers := allowed(grant.AccessToken); !planner || !timers {
		t.Fatalf("consented access denied: planner=%v timers=%v", planner, timers)
	}
	renewed, status, failure := s.exchange(s.cfg.ClientID, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {grant.RefreshToken}, "resource": {s.resource()}})
	if status != 200 {
		t.Fatalf("refresh: %d %s", status, failure)
	}
	if planner, timers := allowed(renewed.AccessToken); !planner || !timers {
		t.Fatalf("refresh lost consent: planner=%v timers=%v", planner, timers)
	}
	s.cfg.ClockPlanner = false
	if planner, timers := allowed(renewed.AccessToken); planner || timers {
		t.Fatal("disabled clock access remained available")
	}
	s.cfg.ClockPlanner = true
	_, err = s.db.Exec("DELETE FROM oauth_clock_timer_consent WHERE grant_key=(SELECT family FROM oauth_grants WHERE hash=?)", hash(renewed.AccessToken))
	if err != nil {
		t.Fatal(err)
	}
	if planner, timers := allowed(renewed.AccessToken); !planner || timers {
		t.Fatalf("planner-only grant changed permissions: planner=%v timers=%v", planner, timers)
	}
	legacy := strings.Repeat("z", 43)
	_, err = s.db.Exec("INSERT INTO oauth_grants(hash,kind,client,redirect,challenge,resource,family,expires) VALUES(?, 'access', ?, '', '', ?, 'legacy', ?)", hash(legacy), s.cfg.ClientID, s.resource(), time.Now().Add(time.Minute).Unix())
	if err != nil {
		t.Fatal(err)
	}
	if planner, timers := allowed(legacy); planner || timers {
		t.Fatal("legacy grant acquired clock consent")
	}
}
