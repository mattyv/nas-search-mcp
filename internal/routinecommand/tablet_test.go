package routinecommand

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattyv/nas-search-mcp/internal/routine"
)

const (
	testToken    = "0123456789abcdef0123456789abcdef"
	testInstance = "abcdefghijklmnopqrstuvwxyz"
	testDevice   = "family-room"
)

func privateRequest(r *http.Request) *http.Request {
	r.Header.Set("Authorization", "Bearer "+testToken)
	return r
}

func openTabletStore(t *testing.T, path string) *routine.Store {
	t.Helper()
	store, err := routine.Open(path, func() time.Time { return time.UnixMilli(1000) })
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestTabletConfiguration(t *testing.T) {
	store := openTabletStore(t, filepath.Join(t.TempDir(), "clock.db"))
	defer store.Close()
	for _, cfg := range []struct{ token, instance, device string }{
		{"", testInstance, testDevice},
		{testToken[:31], testInstance, testDevice},
		{strings.Repeat(" ", 32), testInstance, testDevice},
		{"local-command-preview-only", testInstance, testDevice},
		{auth, testInstance, testDevice},
		{testToken, "", testDevice},
		{testToken, testInstance[:25], testDevice},
		{testToken, strings.Repeat(" ", 26), testDevice},
		{testToken, testInstance, ""},
		{testToken, testInstance, " "},
	} {
		h := NewTablet(store, cfg.token, cfg.instance, cfg.device)
		for _, r := range []*http.Request{review(), post(start)} {
			r.Header.Set("Authorization", "Bearer "+cfg.token)
			check(t, h, r, 404, "")
		}
	}
}

func TestTabletIsolation(t *testing.T) {
	store := openTabletStore(t, filepath.Join(t.TempDir(), "clock.db"))
	defer store.Close()
	h := NewTablet(store, testToken, testInstance, testDevice)
	for _, r := range []*http.Request{review(), post(start)} {
		check(t, h, r, 401, "")
		r.Header.Del("Authorization")
		check(t, h, r, 401, "")
		privateRequest(r)
		r.Header.Add("Authorization", "Bearer "+testToken)
		check(t, h, r, 401, "")
		privateRequest(r)
		for _, key := range []string{"Tailscale-Funnel-Request", "Origin"} {
			r.Header.Set(key, "")
			check(t, h, r, 403, "")
			r.Header.Del(key)
		}
	}
	check(t, h, privateRequest(post(start)), 409, "")
	body := strings.Replace(start, "INSTANCE", testInstance, 1)
	for _, field := range []string{"device", "actor"} {
		spoofed := strings.Replace(body, "{", `{"`+field+`":"spoofed",`, 1)
		check(t, h, privateRequest(post(spoofed)), 400, "")
	}
	check(t, h, privateRequest(review()), 200, `{"version":1,"instance":"`+testInstance+`","revision":0,"nowMs":1000,"current":null}`)
}

func TestTabletDeviceReceiptSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock.db")
	body := strings.Replace(start, "INSTANCE", testInstance, 1)
	func() {
		store := openTabletStore(t, path)
		defer store.Close()
		h := NewTablet(store, testToken, testInstance, testDevice)
		check(t, h, privateRequest(post(body)), 200, `{"version":1,"status":"applied","appliedRevision":1}`)
	}()
	store := openTabletStore(t, path)
	defer store.Close()
	h := NewTablet(store, testToken, testInstance, testDevice)
	check(t, h, privateRequest(review()), 200, `{"version":1,"instance":"`+testInstance+`","revision":1,"nowMs":1000,"current":{"name":"Brush teeth","actor":"Tablet parent","startedMs":1000,"endsMs":121000}}`)
	check(t, h, privateRequest(post(body)), 200, `{"version":1,"status":"replay","appliedRevision":1}`)
	other := NewTablet(store, testToken, testInstance, "second-tablet")
	check(t, other, privateRequest(post(body)), 200, `{"version":1,"status":"stale","appliedRevision":0}`)
}
