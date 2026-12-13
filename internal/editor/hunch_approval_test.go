package editor

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
)

var approvalToken = strings.Repeat("A", 43)

func TestHunchDeleteApprovalGate(t *testing.T) {
	h, f := seeded(t)
	link := "/hunch/delete?request=" + approvalToken
	body := form("request", approvalToken, "confirm", "demo/")
	status(t, do(h, "GET", link, "", noLogin()), http.StatusForbidden)
	status(t, do(h, "POST", "/hunch/delete", body, origin("")), http.StatusForbidden)
	status(t, do(h, "POST", "/hunch/delete", body, login("guest")), http.StatusForbidden)
	status(t, do(h, "GET", "/hunch/delete?request=a", ""), http.StatusBadRequest)
	status(t, do(h, "GET", link+"&request="+approvalToken, ""), http.StatusBadRequest)
	status(t, do(h, "POST", "/hunch/delete", body+"&confirm=other"), http.StatusBadRequest)
	status(t, do(h, "POST", "/hunch/delete", body+"&scope=work"), http.StatusBadRequest)
	status(t, do(h, "POST", link, form("confirm", "demo/")), http.StatusBadRequest)
	if len(f.calls) > 0 {
		t.Error("unexpected store call")
	}
}

type hunchApprovalStore struct {
	*fakeStore
	request memoryapi.HunchRequest
	preview *memoryapi.HunchDeletePreview
	err     error
}

func (s *hunchApprovalStore) Hunch(_ context.Context, roots []string, req memoryapi.HunchRequest) (memoryapi.HunchResult, error) {
	s.lastRoots = roots
	s.request = req
	return memoryapi.HunchResult{DeletePreview: s.preview}, s.err
}

func TestHunchDeleteApprovalReviewAndApply(t *testing.T) {
	p := &memoryapi.HunchDeletePreview{
		Scope: "work/acme", Prefix: "demo/", Digest: "private-digest",
		Items: []memoryapi.HunchDeleteItem{
			{Key: "demo/input", Version: 3, Revisions: 2, Dependents: []string{"demo/derived"}},
			{Key: "demo/derived", Version: 1, Revisions: 1, Inputs: map[string]int{"demo/input": 3, "outside": 5}},
		},
	}
	store := &hunchApprovalStore{fakeStore: newFake(), preview: p}
	h, err := New(store, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	link := "/hunch/delete?request=" + approvalToken
	w := do(h, "GET", link, "")
	status(t, w, 200)
	mustContain(t, w, "work/acme", "demo/input", "demo/derived", "outside", "v3", "v5", "2 revisions", "backups", "Delete permanently",
		`action="/hunch/delete"`, `name="request" value="`+approvalToken+`"`, `name="confirm"`)
	if w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), p.Digest) || strings.Contains(w.Body.String(), "/static/hunch.js") {
		t.Error("unexpected cache, digest or app script")
	}
	if store.request.Op != "delete_review" || store.request.DeleteToken != approvalToken || store.request.Scope != "" || len(store.lastRoots) != 2 {
		t.Fatalf("wrong review %+v", store.request)
	}
	p.Items[1].Blockers = []string{xss}
	w = do(h, "GET", link, "")
	status(t, w, 200)
	mustContain(t, w, "blocked", "&lt;script&gt;")
	if strings.Contains(w.Body.String(), xss) || strings.Contains(w.Body.String(), "<form") {
		t.Error("blocked preview exposed an unsafe control")
	}
	p.Items = p.Items[:1]
	p.Key, p.Prefix = "demo/input", ""
	w = do(h, "GET", link, "")
	status(t, w, 200)
	mustContain(t, w, "exact key", "demo/input")
	store.preview = nil
	body := form("request", approvalToken, "confirm", "demo/input")
	w = do(h, "POST", "/hunch/delete", body)
	status(t, w, 200)
	mustContain(t, w, "Deletion complete")
	if store.request.Op != "delete_apply" || store.request.DeleteToken != approvalToken || store.request.Confirm != "demo/input" || store.request.Key != "" || store.request.Scope != "" {
		t.Fatalf("wrong apply %+v", store.request)
	}
	store.err = memoryapi.ErrConflict
	w = do(h, "POST", "/hunch/delete", body)
	status(t, w, 409)
	mustContain(t, w, "changed")
	store.err = memoryapi.ErrNotFound
	w = do(h, "POST", "/hunch/delete", body)
	status(t, w, 410)
	mustContain(t, w, "expired")
	store.err = memoryapi.ErrInvalid
	w = do(h, "POST", "/hunch/delete", body)
	status(t, w, 400)
	mustContain(t, w, "confirmation")
}

func TestHunchDeleteApprovalSQLite(t *testing.T) {
	h := newHunchEditor(t).(*server)
	call := func(req memoryapi.HunchRequest, want error) memoryapi.HunchResult {
		t.Helper()
		req.Scope = "work/acme"
		result, err := h.store.Hunch(context.Background(), h.roots, req)
		if !errors.Is(err, want) {
			t.Fatalf("%s on %q got %v, want %v", req.Op, req.Key, err, want)
		}
		return result
	}
	for _, k := range []string{"case/a", "case/b", "case-other"} {
		req := memoryapi.HunchRequest{Op: "save", Key: k, Summary: "Test", Source: "editor test", Data: json.RawMessage("{}")}
		if k == "case/b" {
			req.Inputs = map[string]int{"case/a": 1}
		}
		call(req, nil)
	}
	req := memoryapi.HunchRequest{Op: "delete_preview", Prefix: "case/"}
	req.DeleteDigest = call(req, nil).DeletePreview.Digest
	req.Op = "delete_stage"
	token := call(req, nil).DeleteToken
	body := form("request", token, "confirm", "case/")
	post := func(code int) { t.Helper(); status(t, do(h, "POST", "/hunch/delete", body), code) }
	post(400) // Review is mandatory.
	w := do(h, "GET", "/hunch/delete?request="+token, "")
	status(t, w, 200)
	mustContain(t, w, "work/acme", "case/a", "case/b", token)
	status(t, do(h, "POST", "/hunch/delete", form("request", token, "confirm", "case")), 400)
	for _, k := range []string{"case/a", "case/b"} {
		call(memoryapi.HunchRequest{Op: "recall", Key: k}, nil)
	}
	post(200)
	post(410) // A replay cannot delete again.
	for _, k := range []string{"case/a", "case/b"} {
		call(memoryapi.HunchRequest{Op: "recall", Key: k}, memoryapi.ErrNotFound)
	}
	call(memoryapi.HunchRequest{Op: "recall", Key: "case-other"}, nil)
}
