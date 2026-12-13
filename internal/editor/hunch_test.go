package editor

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mattyv/nas-search-mcp/internal/hunch"
	"github.com/mattyv/nas-search-mcp/internal/memory"
)

func newHunchEditor(t *testing.T) http.Handler {
	t.Helper()
	db, err := memory.Open(memory.Config{Path: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	h, err := New(db, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHunchPage(t *testing.T) {
	h := newHunchEditor(t)
	w := do(h, "GET", "/hunch", "")
	status(t, w, 200)
	mustContain(t, w, "Hunch", "/static/hunch.js", "personal", "Experiments", "Diagnostics")
	status(t, do(h, "GET", "/static/hunch.js", ""), 200)
	status(t, do(h, "GET", "/hunch", "", noLogin()), 403)
	status(t, do(h, "POST", "/hunch/edit", "{}", origin("")), 403)
	status(t, do(h, "POST", "/hunch/edit", "{}", noLogin()), 403)
	status(t, do(h, "POST", "/hunch/search", `{"scope":"hidden"}`, ctype("application/json")), 403)
	status(t, do(h, "POST", "/hunch/batch", "{}", ctype("application/json")), 404)
}

func TestHunchOwnerActions(t *testing.T) {
	h := newHunchEditor(t)
	post := func(op, body string, code int) string {
		t.Helper()
		w := do(h, "POST", "/hunch/"+op, body, ctype("application/json"))
		status(t, w, code)
		return w.Body.String()
	}
	edit := `{"key":"sample","summary":"sample","expected":0,"data":{"a":1},"source":"owner","verified":true}`
	post("edit", edit, 200)
	post("edit", edit, 409)
	if !strings.Contains(post("detail", `{"key":"sample"}`, 200), `"origin":"verified"`) {
		t.Error("no owner verification")
	}
	post("edit", `{"key":"child","summary":"b","data":{},"source":"owner","inputs":{"sample":1}}`, 200)
	post("delete", `{"key":"sample","expected":1,"confirm":"sample"}`, 409)
	post("delete", `{"key":"child","expected":1}`, 400)
	post("delete", `{"key":"child","expected":1,"confirm":"child"}`, 200)
	post("delete", `{"key":"sample","expected":1,"confirm":"sample"}`, 200)
	if !strings.Contains(post("self-test", "{}", 200), `"ok":true`) {
		t.Error("self-test failed")
	}
	examples, _ := json.Marshal(hunch.Schema()["examples"])
	if !strings.Contains(post("simulate", string(examples), 200), "4.225") {
		t.Error("missing simulated savings")
	}
	if !strings.Contains(post("simulate", `{"snapshot":{"status":"open","hypotheses":{}},"design":{}}`, 400), "snapshot.hypotheses") {
		t.Error("missing field path")
	}
	if strings.Contains(post("search", "{}", 200), `"key":`) {
		t.Error("simulation left data")
	}
}
