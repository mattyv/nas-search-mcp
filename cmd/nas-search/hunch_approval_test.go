package main

import (
	"context"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/oauth"
	"golang.org/x/crypto/bcrypt"
)

type hunchStageStub struct {
	memoryapi.Store
	requests chan memoryapi.HunchRequest
}

func (s *hunchStageStub) Hunch(ctx context.Context, roots []string, req memoryapi.HunchRequest) (memoryapi.HunchResult, error) {
	if len(roots) != 1 || roots[0] != "personal" {
		return memoryapi.HunchResult{}, memoryapi.ErrScope
	}
	s.requests <- req
	if req.DeleteDigest == "outdated" {
		return memoryapi.HunchResult{}, memoryapi.ErrConflict
	}
	return memoryapi.HunchResult{DeleteToken: strings.Repeat("t", 43)}, nil
}

func TestHunchApprovalFlow(t *testing.T) {
	const editor = "https://owner.example:8444"
	mux := http.NewServeMux()
	ts := httptest.NewServer(mux)
	defer ts.Close()
	hash, err := bcrypt.GenerateFromPassword([]byte("test-only-password-123"), 10)
	if err != nil {
		t.Fatal(err)
	}
	auth, err := oauth.New(oauth.Config{Issuer: ts.URL, DatabasePath: filepath.Join(t.TempDir(), "oauth.db"), PasswordHash: string(hash), ClientID: "nas-claude"})
	if err != nil {
		t.Fatal(err)
	}
	defer auth.Close()
	store := &hunchStageStub{requests: make(chan memoryapi.HunchRequest, 4)}
	a := newHunchApproval(ts.URL, editor, store, []string{"personal"})
	mux.Handle("/hunch/approve", auth.BrowserActionHandler(a, a.known))
	mux.Handle("/", auth.Handler())
	ctx := context.WithValue(context.Background(), privateBearerKey{}, true)
	makeURL := func() string {
		preview := &memoryapi.HunchDeletePreview{Scope: "personal/sub", Prefix: "case/", Digest: "digest"}
		response, err := a.prepare(ctx, preview)
		if err != nil {
			t.Fatal(err)
		}
		preview.Prefix = "changed/"
		target := response["approval_url"].(string)
		if !strings.HasPrefix(target, ts.URL+"/hunch/approve?request=") || response["state"] != "approval_required" {
			t.Fatal(response)
		}
		return target
	}
	target := makeURL()
	bad := httptest.NewRecorder()
	a.ServeHTTP(bad, httptest.NewRequest("GET", target, nil))
	if bad.Code != 401 {
		t.Fatal("no browser authorization", bad.Code)
	}
	browser := browserOAuthClient(t, ts.Client(), ts.URL, target, "test-only-password-123")
	if len(store.requests) != 0 {
		t.Fatal("staged before authenticated return")
	}
	visit := func(method, destination string, expected int) string {
		r, err := http.NewRequest(method, destination, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := browser.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != expected {
			t.Fatalf("expected %d got %d", expected, resp.StatusCode)
		}
		return resp.Header.Get("Location")
	}
	if other := visit("GET", makeURL(), 303); !strings.HasPrefix(other, ts.URL+"/authorize?") {
		t.Fatal("second request must require fresh sign-in")
	}
	visit("GET", target+"&extra=1", 404)
	visit("POST", target, 404)
	if len(store.requests) != 0 {
		t.Fatal("unexpected staging")
	}
	if got := visit("GET", target, 303); got != editor+"/hunch/delete?request="+strings.Repeat("t", 43) {
		t.Fatal("incorrect private redirect")
	}
	if len(store.requests) != 1 {
		t.Fatal("missing staged request")
	}
	req := <-store.requests
	if req.Op != "delete_stage" || req.Scope != "personal/sub" || req.Prefix != "case/" || req.Key != "" || req.DeleteDigest != "digest" {
		t.Fatalf("wrong stage request %+v", req)
	}
	visit("GET", target, 404)
	if len(store.requests) != 0 {
		t.Fatal("replayed staging")
	}
	stale, err := a.prepare(ctx, &memoryapi.HunchDeletePreview{Scope: "personal", Key: "sample", Digest: "outdated"})
	if err != nil {
		t.Fatal(err)
	}
	target = stale["approval_url"].(string)
	browser = browserOAuthClient(t, ts.Client(), ts.URL, target, "test-only-password-123")
	if got := visit("GET", target, 409); got != "" {
		t.Fatal("redirect despite stale selection")
	}
	visit("GET", target, 404)
}

func TestHunchApprovalGuard(t *testing.T) {
	const issuer = "https://public.example"
	store := &hunchStageStub{}
	ctx := context.WithValue(context.Background(), privateBearerKey{}, true)
	p := &memoryapi.HunchDeletePreview{Key: "demo", Scope: "personal", Digest: "digest"}
	for _, origin := range []string{"", "http://owner", "https://owner/other", "https://user@owner", "https://owner?", "https://owner#frag"} {
		if _, err := newHunchApproval(issuer, origin, store, nil).prepare(ctx, p); err == nil {
			t.Fatalf("accepted editor origin %q", origin)
		}
	}
	a := newHunchApproval(issuer, "https://owner", store, nil)
	if _, err := a.prepare(context.Background(), p); err == nil {
		t.Fatal("anonymous approval")
	}
	out, err := a.prepare(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	target := out["approval_url"].(string)
	u, _ := url.Parse(target)
	key := sha256.Sum256([]byte(u.Query().Get("request")))
	pending := a.pending[key]
	pending.expires = time.Now().Add(-time.Second)
	a.pending[key] = pending
	if a.known(httptest.NewRequest("GET", target, nil)) {
		t.Fatal("expired request accepted")
	}
}
