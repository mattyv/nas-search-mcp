package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/oauth"
	"github.com/mattyv/nas-search-mcp/internal/policy"
)

// The MCP link only starts sign-in. A fresh browser grant exchanges it
// once for a private editor review, never for a deletion on this listener.
type hunchApproval struct {
	issuer, editor string
	store          memoryapi.Store
	roots          []string
	mu             sync.Mutex
	pending        map[[32]byte]pendingHunch
}
type pendingHunch struct {
	stage   memoryapi.HunchRequest
	expires time.Time
}

func newHunchApproval(issuer, editorOrigin string, store memoryapi.Store, roots []string) *hunchApproval {
	// Match the editor's exact HTTPS origin format. Neither MCP arguments
	// nor request headers can select the destination of this redirect.
	u, err := url.Parse(editorOrigin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || strings.ContainsAny(editorOrigin, "?#") || u.String() != editorOrigin || store == nil {
		return nil
	}
	return &hunchApproval{issuer: issuer, editor: editorOrigin, store: store, roots: roots, pending: make(map[[32]byte]pendingHunch)}
}

func (a *hunchApproval) prepare(ctx context.Context, p *memoryapi.HunchDeletePreview) (map[string]any, error) {
	bearer, _ := ctx.Value(privateBearerKey{}).(bool)
	if !policy.CanPrepareUpgrade(a != nil, oauth.AuthenticatedKey(ctx) != "", bearer) {
		return nil, errors.New("deletion requires authenticated MCP, browser OAuth and the private HTTPS memory editor")
	}
	nonce, err := randomUpgradeToken()
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for key, req := range a.pending {
		if !policy.HunchReviewActive(now.UnixNano(), req.expires.UnixNano()) {
			delete(a.pending, key)
		}
	}
	if !policy.HunchReviewSpace(len(a.pending)) {
		return nil, errors.New("too many pending approvals, try again in five minutes")
	}
	expires := now.Add(5 * time.Minute)
	a.pending[sha256.Sum256([]byte(nonce))] = pendingHunch{
		stage:   memoryapi.HunchRequest{Op: "delete_stage", Scope: p.Scope, Key: p.Key, Prefix: p.Prefix, DeleteDigest: p.Digest},
		expires: expires,
	}
	return map[string]any{
		"state":        "approval_required",
		"approval_url": a.issuer + "/hunch/approve?request=" + nonce,
		"expires_at":   expires.UTC().Format(time.RFC3339),
		"message":      "No records deleted. Open approval_url yourself with private Tailscale access, sign in and review the exact selection in the memory editor. Never send your password in chat.",
	}, nil
}

func (a *hunchApproval) lookup(r *http.Request, consume bool) (pendingHunch, bool) {
	nonce := r.URL.Query().Get("request")
	if r.Method != http.MethodGet || len(nonce) != 43 {
		return pendingHunch{}, false
	}
	key := sha256.Sum256([]byte(nonce))
	a.mu.Lock()
	defer a.mu.Unlock()
	req, ok := a.pending[key]
	active := ok && policy.HunchReviewActive(time.Now().UnixNano(), req.expires.UnixNano())
	if consume || !active {
		delete(a.pending, key)
	}
	return req, active
}

func (a *hunchApproval) known(r *http.Request) bool {
	_, ok := a.lookup(r, false)
	return ok
}

func (a *hunchApproval) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
	if oauth.BrowserActionKey(r.Context()) == "" {
		http.Error(w, "OAuth sign-in required", http.StatusUnauthorized)
		return
	}
	req, ok := a.lookup(r, true)
	if !ok {
		http.NotFound(w, r)
		return
	}
	result, err := a.store.Hunch(r.Context(), a.roots, req.stage)
	if errors.Is(err, memoryapi.ErrConflict) || errors.Is(err, memoryapi.ErrNotFound) {
		http.Error(w, "Selection changed. Request a new preview. Nothing was deleted.", http.StatusConflict)
		return
	}
	if err != nil || len(result.DeleteToken) != 43 {
		http.Error(w, "Private review unavailable. Request a new link. Nothing was deleted.", http.StatusServiceUnavailable)
		return
	}
	// A Location header only. Do not include the private handoff in an HTML body.
	w.Header().Set("Location", a.editor+"/hunch/delete?request="+url.QueryEscape(result.DeleteToken))
	w.WriteHeader(http.StatusSeeOther)
}
