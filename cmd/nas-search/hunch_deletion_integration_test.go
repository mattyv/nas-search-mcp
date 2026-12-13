package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/app"
	"github.com/mattyv/nas-search-mcp/internal/editor"
	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/oauth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/crypto/bcrypt"
)

// Cross both HTTP listeners and the real memory socket. The final editor
// request simulates Serve's owner header without exposing a network port.
func TestHunchDeleteBrowserRoundTrip(t *testing.T) {
	const owner = "test@example.com"
	const origin = "https://owner.example:8444"
	const token = "private-hunch-test-credential"
	const password = "test-only-password-123"
	roots := []string{"personal"}
	live := newLiveMemory(t, roots)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	ui, err := editor.New(live.store, editor.Config{Owner: owner, Origin: origin, Roots: roots, DefaultScope: roots[0]})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	public := httptest.NewServer(mux)
	defer public.Close()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		t.Fatal(err)
	}
	auth, err := oauth.New(oauth.Config{Issuer: public.URL, DatabasePath: filepath.Join(t.TempDir(), "oauth.db"), PasswordHash: string(hash), ClientID: "nas-claude"})
	if err != nil {
		t.Fatal(err)
	}
	defer auth.Close()
	approvals := newHunchApproval(public.URL, origin, live.client, roots)
	mux.Handle("/hunch/approve", hardenPublic(auth.BrowserActionHandler(approvals, approvals.known), log.New(io.Discard, "", 0)))
	mux.Handle("/", auth.Handler())
	a, err := app.New(t.TempDir(), t.TempDir(), "python3", "", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Store.Close()
	srv := buildMCPServer(a, nil)
	registerMemoryTools(srv, live.client, roots, roots[0], origin, approvals)
	private := httptest.NewServer(buildPrivateHandler(srv, token, a))
	defer private.Close()
	cl := mcp.NewClient(&mcp.Implementation{Name: "delete-test", Version: "1"}, nil)
	sess, err := cl.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: private.URL + "/mcp", HTTPClient: &http.Client{Transport: bearerTransport{token: token, base: private.Client().Transport}}, DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.Close()
	for _, tc := range []struct{ name, field, selector, key string }{
		{"hunch_delete", "key", "demo/single", "demo/single"},
		{"hunch_delete_prefix", "prefix", "demo/batch/", "demo/batch/one"},
	} {
		req := memoryapi.HunchRequest{Scope: "personal", Key: tc.key, Op: "save", Source: "test", Summary: "fixture", Data: []byte("{}")}
		if _, err := live.client.Hunch(ctx, roots, req); err != nil {
			t.Fatal(err)
		}
		req.Op = "recall"
		out, err := sess.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: map[string]any{tc.field: tc.selector}})
		if err != nil || out.IsError {
			t.Fatal(tc.name, err, out)
		}
		result := out.StructuredContent.(map[string]any)
		if result["state"] != "approval_required" || result["delete_token"] != nil {
			t.Fatal("missing approval boundary")
		}
		link := result["approval_url"].(string)
		browser := browserOAuthClient(t, public.Client(), public.URL, link, password)
		resp, err := browser.Get(link)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		loc, err := resp.Location()
		if err != nil || resp.StatusCode != 303 || !strings.HasPrefix(loc.String(), origin+"/hunch/delete?request=") {
			t.Fatal("editor redirect missing", resp.StatusCode, err)
		}
		review := httptest.NewRequest("GET", loc.String(), nil)
		review.Header.Set("Tailscale-User-Login", owner)
		w := httptest.NewRecorder()
		ui.ServeHTTP(w, review)
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.key) {
			t.Fatal("missing preview", w.Code)
		}
		if _, err := live.client.Hunch(ctx, roots, req); err != nil {
			t.Fatal("premature deletion", err)
		}
		form := url.Values{"request": {loc.Query().Get("request")}, "confirm": {tc.selector}}
		post := httptest.NewRequest("POST", origin+"/hunch/delete", strings.NewReader(form.Encode()))
		post.Header.Set("Origin", origin)
		post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		post.Header.Set("Tailscale-User-Login", owner)
		w = httptest.NewRecorder()
		ui.ServeHTTP(w, post)
		if w.Code != 200 {
			t.Fatal("approval failed", w.Code)
		}
		if _, err := live.client.Hunch(ctx, roots, req); !errors.Is(err, memoryapi.ErrNotFound) {
			t.Fatal("still present", err)
		}
	}
}
