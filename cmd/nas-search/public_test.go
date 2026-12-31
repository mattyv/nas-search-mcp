package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPublicBoundary(t *testing.T) {
	var logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	h := hardenPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/large" {
			w.Write(bytes.Repeat([]byte("x"), publicResponseLimit+1))
			return
		}
		w.Header().Set("WWW-Authenticate", "Bearer resource_metadata=\"https://example.test/.well-known/oauth-protected-resource/mcp\"")
		w.WriteHeader(http.StatusUnauthorized)
	}), logger)
	r := httptest.NewRequest("POST", "http://localhost/mcp?password=private-passcode", strings.NewReader("private document"))
	r.Header.Set("Authorization", "Bearer private-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 || !strings.Contains(w.Header().Get("WWW-Authenticate"), "resource_metadata") {
		t.Fatalf("unauthenticated challenge lost: %d", w.Code)
	}
	for _, secret := range []string{"private-passcode", "private-token", "private document"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("secret appeared in request log")
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "http://localhost/large", nil))
	if w.Code != http.StatusBadGateway || w.Body.Len() > 1024 {
		t.Fatalf("response cap failed: %d %d", w.Code, w.Body.Len())
	}
}

func TestPublicRequestRateLimit(t *testing.T) {
	h := hardenPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }), log.New(&bytes.Buffer{}, "", 0))
	limited := false
	for i := 0; i < 100; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "http://localhost/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call"}`)))
		if w.Code == 429 {
			if w.Header().Get("Retry-After") == "" {
				t.Fatal("rate limit omitted Retry-After")
			}
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("public requests were not rate limited")
	}
}

func TestPublicProtocolTrafficDoesNotSpendCallLimit(t *testing.T) {
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	protocol := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
	}
	for i := 0; i < 100; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(protocol[i%len(protocol)])))
		if w.Code != http.StatusNoContent {
			t.Fatalf("protocol request %d got %d", i+1, w.Code)
		}
	}
	for i := 0; i < 5; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"search"}}`)))
		if w.Code != http.StatusNoContent {
			t.Fatalf("tools/call %d after protocol startup got %d", i+1, w.Code)
		}
	}
}

func TestPublicRequestBodyInspectionStaysBounded(t *testing.T) {
	var seen int
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		seen = len(b)
		if len(b) > 64*1024 || (len(b) == 64*1024 && err == nil) {
			t.Errorf("body was not bounded: bytes=%d err=%v", len(b), err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		body string
		want int
	}{{"{malformed", http.StatusNoContent}, {strings.Repeat("x", 2*1024*1024), http.StatusRequestEntityTooLarge}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(tc.body)))
		if w.Code != tc.want || seen > 64*1024 {
			t.Fatalf("bounded body handling failed: status=%d bytes=%d", w.Code, seen)
		}
	}
}

func TestPublicShortBurstFitsMobileReconnect(t *testing.T) {
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for i := 0; i < 40; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call"}`)))
		if w.Code != 204 {
			t.Fatalf("benign reconnect request %d got %d", i+1, w.Code)
		}
	}
}

func TestPublicConcurrentRequestsWaitForSlot(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{}, 2)
	var count atomic.Int32
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) <= 2 {
			entered <- struct{}{}
			<-release
		}
		w.WriteHeader(204)
	}))
	first := make(chan int, 2)
	for _, name := range []string{"search", "index_status"} {
		go func(name string) {
			w := httptest.NewRecorder()
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `"}}`
			h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(body)))
			first <- w.Code
		}(name)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("first two requests did not enter")
		}
	}
	third := make(chan int, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"search"}}`)))
		third <- w.Code
	}()
	<-started
	time.Sleep(30 * time.Millisecond)
	release <- struct{}{}
	release <- struct{}{}
	var got int
	select {
	case got = <-third:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("third request did not finish")
	}
	close(release)
	for i := 0; i < 2; i++ {
		select {
		case code := <-first:
			if code != 204 {
				t.Fatalf("first request got %d", code)
			}
		case <-time.After(time.Second):
			t.Fatal("first request did not finish")
		}
	}
	if got != 204 {
		t.Fatalf("briefly overlapping request got %d", got)
	}
}

func TestPublicStatusAndUpgradeCallsRemainAvailableDuringSlowSearch(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	defer close(release)
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		if request.Params.Name == "search" {
			entered <- struct{}{}
			<-release
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	go func() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search"}}`)))
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("slow search did not occupy normal slot")
	}
	for _, name := range []string{"index_status", "upgrade_status", "upgrade_from_main"} {
		result := make(chan int, 1)
		go func() {
			w := httptest.NewRecorder()
			body := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + name + `"}}`
			h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(body)))
			result <- w.Code
		}()
		select {
		case code := <-result:
			if code != http.StatusNoContent {
				t.Fatalf("%s returned %d while searches were busy", name, code)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s blocked behind slow searches", name)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)))
	if w.Code != http.StatusNoContent {
		t.Fatalf("tools/list returned %d while search was busy", w.Code)
	}
}

func TestPublicQueueStaysBounded(t *testing.T) {
	release := make(chan struct{})
	closed := false
	defer func() {
		if !closed {
			close(release)
		}
	}()
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	done := make(chan int, 150)
	for i := 0; i < cap(done); i++ {
		go func() {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)))
			done <- w.Code
		}()
	}
	select {
	case code := <-done:
		if code != 429 {
			t.Fatalf("full queue returned %d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("full queue accepted unbounded waiters")
	}
	close(release)
	closed = true
	for i := 1; i < cap(done); i++ {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("queued requests did not finish")
		}
	}
}

// Cold model work can occupy the search slot beyond the former 15s queue wait.
func TestAuthenticatedSearchWaitsPastFifteenSeconds(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	var calls atomic.Int32
	h := admitMCP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			entered <- struct{}{}
			<-release
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	results := make(chan int, 2)
	run := func() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search"}}`)).WithContext(ctx))
		results <- w.Code
	}
	go run()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("initial search did not start")
	}
	go run()
	select {
	case code := <-results:
		t.Fatalf("queued search returned before capacity opened: %d", code)
	case <-time.After(16 * time.Second):
	}
	unblock()
	for i := 0; i < 2; i++ {
		select {
		case code := <-results:
			if code != http.StatusNoContent {
				t.Fatalf("search status: %d", code)
			}
		case <-time.After(time.Second):
			t.Fatal("search did not finish")
		}
	}
}

func TestAuthenticatedWaitingSearchCancellationReleasesCapacity(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	h := admitMCP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "search") {
			entered <- struct{}{}
			<-release
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"method":"tools/call","params":{"name":"search"}}`)))
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("search did not start")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"method":"tools/call","params":{"name":"search"}}`)).WithContext(ctx))
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("queued request returned before cancellation")
	case <-time.After(50 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("cancelled search kept waiting")
	}
	statusDone := make(chan int, 1)
	go func() {
		status := httptest.NewRecorder()
		h.ServeHTTP(status, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"method":"tools/call","params":{"name":"index_status"}}`)))
		statusDone <- status.Code
	}()
	select {
	case code := <-statusDone:
		if code != 204 {
			t.Fatalf("status during busy search: %d", code)
		}
	case <-time.After(time.Second):
		t.Fatal("status blocked behind search")
	}
	unblock()
	select {
	case <-entered:
		t.Fatal("cancelled request ran after capacity freed")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestPublicWaitingTimeoutStillReturnsRetryGuidance(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	defer close(release)
	h := admitPublicWithWait(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { entered <- struct{}{}; <-release }), 50*time.Millisecond)
	go h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"method":"tools/call","params":{"name":"search"}}`)))
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("search did not start")
	}
	w := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"method":"tools/call","params":{"name":"search"}}`)))
	if w.Code != 429 || w.Header().Get("Retry-After") != "1" || time.Since(start) < 40*time.Millisecond {
		t.Fatalf("timeout response: status=%d retry=%s", w.Code, w.Header().Get("Retry-After"))
	}
}

// slowLanes returns a handler where the named tools hold their lane until release closes.
func slowLanes(t *testing.T, slow ...string) (http.Handler, func(string) chan int, chan string) {
	t.Helper()
	entered := make(chan string, 8)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	h := admitPublic(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Params struct {
				Name string `json:"name"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		for _, name := range slow {
			if request.Params.Name == name {
				entered <- name
				<-release
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	call := func(name string) chan int {
		result := make(chan int, 1)
		go func() {
			w := httptest.NewRecorder()
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `"}}`
			h.ServeHTTP(w, httptest.NewRequest("POST", "/mcp", strings.NewReader(body)))
			result <- w.Code
		}()
		return result
	}
	return h, call, entered
}

func waitEntered(t *testing.T, entered chan string, count int) {
	t.Helper()
	for i := 0; i < count; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("slow calls did not occupy their lanes")
		}
	}
}

func expectPrompt(t *testing.T, result chan int, name string) {
	t.Helper()
	select {
	case code := <-result:
		if code != http.StatusNoContent {
			t.Fatalf("%s returned %d", name, code)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("%s waited behind another lane", name)
	}
}

func TestPublicVacuumCallsSkipSearchAndStatusLanes(t *testing.T) {
	_, call, entered := slowLanes(t, "search", "index_status")
	call("search")
	call("index_status")
	waitEntered(t, entered, 2)
	expectPrompt(t, call("vacuum_status"), "vacuum_status")
}

func TestPublicSlowVacuumCallDoesNotBlockStatusOrSearch(t *testing.T) {
	_, call, entered := slowLanes(t, "vacuum_map")
	call("vacuum_map")
	waitEntered(t, entered, 1)
	expectPrompt(t, call("upgrade_status"), "upgrade_status")
	expectPrompt(t, call("search"), "search")
}

func TestPublicClockCallsSkipBusyLanes(t *testing.T) {
	_, call, entered := slowLanes(t, "search", "index_status", "vacuum_map")
	call("search")
	call("index_status")
	call("vacuum_map")
	waitEntered(t, entered, 3)
	for _, name := range []string{"routine_state", "routine_timer", "routine_adjust", "routine_week", "routine_template", "routine_schedule"} {
		expectPrompt(t, call(name), name)
	}
}

func TestSlowClockDoesNotBlockSearch(t *testing.T) {
	_, call, entered := slowLanes(t, "routine_week")
	call("routine_week")
	waitEntered(t, entered, 1)
	expectPrompt(t, call("search"), "search")
	expectPrompt(t, call("upgrade_status"), "upgrade_status")
}
