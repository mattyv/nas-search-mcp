package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/mattyv/nas-search-mcp/internal/routine"
	"github.com/mattyv/nas-search-mcp/internal/routinecommand"
	"github.com/mattyv/nas-search-mcp/internal/routinedisplay"
)

type enrollment struct{ device, read, write string }
type credentials map[[sha256.Size]byte]http.Handler

func withTablets(store *routine.Store, parent http.Handler, legacy, path string, updates http.Handler, voice *voiceService) (http.Handler, error) {
	if path == "" {
		return parent, nil
	}
	devices, err := loadTablets(path, legacy)
	if err != nil {
		return nil, err
	}
	instance, err := store.SyncInstance(context.Background())
	if err != nil {
		return nil, err
	}
	reads, writes, updateReads, voices := credentials{}, credentials{}, credentials{}, credentials{}
	for _, d := range devices {
		// Each credential pair must identify the same database and device.
		digest := sha256.Sum256([]byte(instance + "\x00" + d.device))
		scope := base64.RawURLEncoding.EncodeToString(digest[:])
		updateReads[bearer(d.read)] = updates
		voices[bearer(d.write)] = voice.tablet(scope, d.device)
		reads[bearer(d.read)] = readRoutes(store, d.read, scope)
		writes[bearer(d.write)] = routinecommand.NewTablet(store, d.write, scope, d.device)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/update", "/v1/update.apk":
			updateReads.ServeHTTP(w, r)
		case "/v1/voice":
			voices.ServeHTTP(w, r)
		case routinedisplay.OfflinePath:
			if reads[requestKey(r)] != nil && voice.enabled() {
				w.Header().Set("X-Clock-Voice", "enabled")
			}
			reads.ServeHTTP(w, r)
		case routinedisplay.Path:
			if legacy != "" && requestKey(r) == bearer(legacy) {
				parent.ServeHTTP(w, r)
				return
			}
			reads.ServeHTTP(w, r)
		case routinecommand.Review, routinecommand.Commands:
			writes.ServeHTTP(w, r)
		default:
			parent.ServeHTTP(w, r)
		}
	}), nil
}

func readRoutes(store *routine.Store, token, instance string) http.Handler {
	display := routinedisplay.New(store, token)
	offline := routinedisplay.Offline(store, token, instance)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == routinedisplay.Path {
			display.ServeHTTP(w, r)
			return
		}
		offline.ServeHTTP(w, r)
	})
}

// Dispatch to the device's own handler, which checks the token again.
func (c credentials) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if len(r.Header.Values("Origin")) != 0 || len(r.Header.Values("Tailscale-Funnel-Request")) != 0 {
		http.Error(w, "Private tablet only.", http.StatusForbidden)
		return
	}
	h := c[requestKey(r)]
	if h == nil || len(r.Header.Values("Authorization")) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "Tablet credential required.", http.StatusUnauthorized)
		return
	}
	h.ServeHTTP(w, r)
}

func requestKey(r *http.Request) [sha256.Size]byte {
	return sha256.Sum256([]byte(r.Header.Get("Authorization")))
}
func bearer(token string) [sha256.Size]byte { return sha256.Sum256([]byte("Bearer " + token)) }

var deviceName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var tabletToken = regexp.MustCompile("^[a-zA-Z0-9_-]{32,128}$")
var invalidTablets = errors.New("check ROUTINE_TABLETS_FILE path, permissions, device names and unique credentials")

func loadTablets(path, legacy string) ([]enrollment, error) {
	if !filepath.IsAbs(path) {
		return nil, invalidTablets
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, invalidTablets
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 16384 {
		return nil, invalidTablets
	}
	var devices []enrollment
	names := map[string]bool{}
	keys := map[string]bool{legacy: true}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 3 {
			return nil, invalidTablets
		}
		d := enrollment{fields[0], fields[1], fields[2]}
		if !deviceName.MatchString(d.device) || names[d.device] {
			return nil, invalidTablets
		}
		for _, key := range []string{d.read, d.write} {
			if !tabletToken.MatchString(key) || keys[key] {
				return nil, invalidTablets
			}
			keys[key] = true
		}
		names[d.device] = true
		devices = append(devices, d)
	}
	if scanner.Err() != nil || len(devices) == 0 {
		return nil, invalidTablets
	}
	return devices, nil
}
