package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	hermesTestOwner = "owner-example-only-credential-long-enough"
	hermesTestToken = "hermes-example-only-credential-long-enough"
)

func hermesProbe(t *testing.T, ts *httptest.Server, path, token string, want int) {
	t.Helper()
	for _, method := range []string{"GET", "POST", "DELETE"} {
		req, err := http.NewRequest(method, ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s got %d, want %d", method, path, resp.StatusCode, want)
		}
	}
}

func TestHermesPrivateCredentials(t *testing.T) {
	for _, bad := range []string{"", "short", hermesTestOwner} {
		t.Setenv("NAS_HERMES_TOKEN", bad)
		ts := httptest.NewServer(buildHTTPHandler(&app.App{}, hermesTestOwner))
		hermesProbe(t, ts, "/hermes/mcp", bad, 404)
		ts.Close()
	}
	t.Setenv("NAS_HERMES_TOKEN", hermesTestToken)
	ts := httptest.NewServer(buildHTTPHandler(&app.App{}, hermesTestOwner))
	defer ts.Close()
	hermesProbe(t, ts, "/hermes/mcp", "", 401)
	hermesProbe(t, ts, "/hermes/mcp", hermesTestOwner, 401)
	hermesProbe(t, ts, "/mcp", hermesTestToken, 401)
}

func hermesConnect(t *testing.T, ts *httptest.Server, path, token string) *mcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "integration-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: ts.URL + path, HTTPClient: &http.Client{Transport: bearerTransport{token: token, base: ts.Client().Transport}},
		DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func TestHermesReadOnly(t *testing.T) {
	t.Setenv("NAS_HERMES_TOKEN", hermesTestToken)
	t.Setenv("NAS_UPGRADE_DIR", t.TempDir())
	t.Setenv("NAS_SYNOLOGY_PHOTOS_SOCKET", "/private/photos.sock")
	root := t.TempDir()
	for _, name := range []string{"allowed", "denied"} {
		if err := os.Mkdir(filepath.Join(root, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name, "test.txt"), []byte("test content"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a, err := app.New(root, t.TempDir(), "python3", "", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	if err := a.ConfigureAccess([]string{"allowed"}, nil); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(buildHTTPHandler(a, hermesTestOwner))
	t.Cleanup(ts.Close)
	session := hermesConnect(t, ts, "/hermes/mcp", hermesTestToken)
	assertHermesTools(t, session, []string{"browse", "find_files", "list_folders", "read_document", "read_file", "search"})
	for _, folder := range []string{"allowed", "denied"} {
		got, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "read_file", Arguments: map[string]string{"path": folder + "/test.txt"}})
		if err != nil || got.IsError != (folder == "denied") {
			t.Fatal(folder, got, err)
		}
	}
	for _, name := range []string{"upgrade_from_main", "fetch_file", "download_link", "index_status", "photos_people", "hunch_save", "journal_append"} {
		if _, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{}}); err == nil {
			t.Fatalf("unexpected registration of %s", name)
		}
	}
	owner := hermesConnect(t, ts, "/mcp", hermesTestOwner)
	if got, err := owner.CallTool(t.Context(), &mcp.CallToolParams{Name: "index_status", Arguments: map[string]any{}}); err != nil || got.IsError {
		t.Fatal(got, err)
	}
}

func assertHermesTools(t *testing.T, session *mcp.ClientSession, want []string) {
	t.Helper()
	list, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint || strings.Contains(tool.Description, "photos_people") || strings.Contains(tool.Description, "download_link") || strings.Contains(tool.Description, "fetch_file") {
			t.Errorf("misleading read-only tool: %s", tool.Name)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		t.Fatalf("Hermes got %v, want %v", names, want)
	}
}

func TestHermesScopedHunch(t *testing.T) {
	t.Setenv("NAS_HERMES_TOKEN", hermesTestToken)
	live := newLiveMemory(t, []string{"personal", "work"})
	seed := live.assistant([]string{"personal", "work"})
	for _, scope := range []string{"personal", "work"} {
		if _, msg := seed("hunch_observe", map[string]any{"key": "test", "scope": scope, "event": "one", "successes": 1, "failures": 2, "source": "demo"}); msg != "" {
			t.Fatal(msg)
		}
	}
	mem := &memorySetup{client: live.client, roots: []string{"personal"}, defaultScope: "personal"}
	a := &app.App{}
	owner := buildMCPServer(a, nil)
	registerMemoryTools(owner, mem.client, mem.roots, mem.defaultScope, "")
	ts := httptest.NewServer(buildPrivateHandler(owner, hermesTestOwner, a, mem))
	t.Cleanup(ts.Close)
	session := hermesConnect(t, ts, "/hermes/mcp", hermesTestToken)
	assertHermesTools(t, session, []string{"browse", "find_files", "hunch_history", "hunch_investigate", "hunch_recall", "hunch_search", "list_folders", "read_document", "read_file", "search"})
	for _, scope := range []string{"personal", "work"} {
		res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "hunch_recall", Arguments: map[string]string{"key": "test", "scope": scope}})
		if err != nil || res.IsError != (scope == "work") {
			t.Fatal(scope, res, err)
		}
	}
	if _, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "hunch_observe", Arguments: map[string]any{"key": "test", "event": "two", "successes": 1, "failures": 1, "source": "demo"}}); err == nil {
		t.Fatal("Hermes could call hunch_observe")
	}
}
