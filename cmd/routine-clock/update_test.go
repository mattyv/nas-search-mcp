package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTabletUpdatePrivateUploadAndDownload(t *testing.T) {
	key := testTablet("update")
	deviceConfig(t, setupDevices(t), key.line())
	h, stop, err := parentHandler(filepath.Join(t.TempDir(), "clock.db"), parentOrigin, []string{calendarLogin}, time.Now, "")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	apk := "test apk"
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(apk)))
	upload := httptest.NewRequest(http.MethodPost, parentOrigin+"/tablet-update", strings.NewReader(apk))
	upload.Header.Set("Origin", parentOrigin)
	upload.Header.Set("Tailscale-User-Login", calendarLogin)
	upload.Header.Set("Content-Type", "application/vnd.android.package-archive")
	upload.Header.Set("X-Clock-Version", "3")
	upload.Header.Set("X-Clock-SHA256", sum)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, upload)
	if w.Code != http.StatusNoContent {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	data := tabletResponse(t, h, "/v1/update", key.read, "", 200)
	if !strings.Contains(data, `"versionCode":3`) || !strings.Contains(data, sum) {
		t.Fatalf("metadata: %s", data)
	}
	if got := tabletResponse(t, h, "/v1/update.apk", key.read, "", 200); got != apk {
		t.Fatalf("apk: %q", got)
	}
	tabletResponse(t, h, "/v1/update", key.write, "", 401)
}

func TestParentDownloadsUpdate(t *testing.T) {
	key := testTablet("update")
	deviceConfig(t, setupDevices(t), key.line())
	h, stop, err := parentHandler(filepath.Join(t.TempDir(), "clock.db"), parentOrigin, []string{calendarLogin}, time.Now, "")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	apk := "first install"
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(apk)))
	req := httptest.NewRequest(http.MethodPost, parentOrigin+"/tablet-update", strings.NewReader(apk))
	req.Header.Set("Origin", parentOrigin)
	req.Header.Set("Tailscale-User-Login", calendarLogin)
	req.Header.Set("Content-Type", "application/vnd.android.package-archive")
	req.Header.Set("X-Clock-Version", "3")
	req.Header.Set("X-Clock-SHA256", sum)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	req = httptest.NewRequest(http.MethodGet, parentOrigin+"/tablet-update", nil)
	req.Header.Set("Tailscale-User-Login", calendarLogin)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || w.Body.String() != apk || w.Header().Get("Content-Disposition") != `attachment; filename="RoutineClock.apk"` {
		t.Fatalf("download: %d %q %q", w.Code, w.Body.String(), w.Header().Get("Content-Disposition"))
	}
}

func TestUpdateRejectsUntrustedRequestsAndBadDigest(t *testing.T) {
	key := testTablet("update")
	deviceConfig(t, setupDevices(t), key.line())
	h, stop, err := parentHandler(filepath.Join(t.TempDir(), "clock.db"), parentOrigin, []string{calendarLogin}, time.Now, "")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	makeUpload := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, parentOrigin+"/tablet-update", strings.NewReader("apk"))
		r.Header.Set("Origin", parentOrigin)
		r.Header.Set("Tailscale-User-Login", calendarLogin)
		r.Header.Set("Content-Type", apkMediaType)
		r.Header.Set("X-Clock-Version", "3")
		r.Header.Set("X-Clock-SHA256", fmt.Sprintf("%x", sha256.Sum256([]byte("apk"))))
		return r
	}
	for name, change := range map[string]func(*http.Request){
		"wrong parent":     func(r *http.Request) { r.Header.Set("Tailscale-User-Login", "other") },
		"funnel":           func(r *http.Request) { r.Header.Set("Tailscale-Funnel-Request", "true") },
		"origin":           func(r *http.Request) { r.Header.Set("Origin", "https://other.invalid") },
		"hash":             func(r *http.Request) { r.Header.Set("X-Clock-SHA256", strings.Repeat("0", 64)) },
		"version overflow": func(r *http.Request) { r.Header.Set("X-Clock-Version", "2147483648") },
		"version":          func(r *http.Request) { r.Header.Set("X-Clock-Version", "0") },
		"size":             func(r *http.Request) { r.ContentLength = maxAPKSize + 1 },
	} {
		t.Run(name, func(t *testing.T) {
			r := makeUpload()
			change(r)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code < 400 {
				t.Fatalf("accepted %s", name)
			}
		})
	}
	tabletResponse(t, h, "/v1/update", key.read, "", 404)
	readPost := makeUpload()
	readPost.URL.Path = "/v1/update"
	readPost.Header.Del("Origin")
	readPost.Header.Del("Tailscale-User-Login")
	readPost.Header.Set("Authorization", "Bearer "+key.read)
	postResult := httptest.NewRecorder()
	h.ServeHTTP(postResult, readPost)
	if postResult.Code != http.StatusMethodNotAllowed {
		t.Fatalf("read token upload: %d", postResult.Code)
	}
	for _, header := range []string{"Origin", "Tailscale-Funnel-Request"} {
		r := httptest.NewRequest(http.MethodGet, parentOrigin+"/v1/update", nil)
		r.Header.Set("Authorization", "Bearer "+key.read)
		r.Header.Set(header, "true")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("%s: %d", header, w.Code)
		}
	}
	demo, cleanup, err := demoHandler(demoHost)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	r := makeUpload()
	r.Host = demoHost
	r.Header.Set("Origin", "http://"+demoHost)
	w := httptest.NewRecorder()
	demo.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("demo upload: %d", w.Code)
	}
}

func TestUpdateAtomicReplacement(t *testing.T) {
	s := newUpdateStore(filepath.Join(t.TempDir(), "clock.apk"))
	payloads := []string{strings.Repeat("a", 4096), strings.Repeat("b", 8192)}
	save := func(body string, version int64) error {
		return s.save(strings.NewReader(body), updateInfo{VersionCode: version, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(body))), Size: int64(len(body))})
	}
	if err := save(payloads[0], 1); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 50; i++ {
			if err := save(payloads[i%2], int64(i+1)); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for i := 0; i < 100; i++ {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/update.apk", nil))
		if w.Code != 200 || (w.Body.String() != payloads[0] && w.Body.String() != payloads[1]) {
			t.Fatalf("partial read: %d %d", w.Code, w.Body.Len())
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("file permissions: %v %v", info, err)
	}
}
