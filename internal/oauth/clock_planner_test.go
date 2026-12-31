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
	allowed := func(token string) bool {
		t.Helper()
		result := false
		handler := s.Protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { result = ClockPlannerAllowed(r.Context()) }))
		req := httptest.NewRequest("POST", "/mcp", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != 200 {
			t.Fatalf("bearer rejected: %d", response.Code)
		}
		return result
	}
	if !allowed(grant.AccessToken) {
		t.Fatal("consented access denied")
	}
	renewed, status, failure := s.exchange(s.cfg.ClientID, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {grant.RefreshToken}, "resource": {s.resource()}})
	if status != 200 {
		t.Fatalf("refresh: %d %s", status, failure)
	}
	if !allowed(renewed.AccessToken) {
		t.Fatal("refresh lost consent")
	}
	s.cfg.ClockPlanner = false
	if allowed(renewed.AccessToken) {
		t.Fatal("disabled planner remained available")
	}
	s.cfg.ClockPlanner = true
	legacy := strings.Repeat("z", 43)
	_, err = s.db.Exec("INSERT INTO oauth_grants(hash,kind,client,redirect,challenge,resource,family,expires) VALUES(?, 'access', ?, '', '', ?, 'legacy', ?)", hash(legacy), s.cfg.ClientID, s.resource(), time.Now().Add(time.Minute).Unix())
	if err != nil {
		t.Fatal(err)
	}
	if allowed(legacy) {
		t.Fatal("legacy grant acquired planner consent")
	}
}
