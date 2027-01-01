package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

const maxAPKSize = 32 << 20
const apkMediaType = "application/vnd.android.package-archive"

var apkDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

type updateInfo struct {
	VersionCode int64  `json:"versionCode"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
}
type updateStore struct{ path string }

func newUpdateStore(path string) *updateStore { return &updateStore{path: path} }

func (s *updateStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if r.URL.Path != "/tablet-update" {
			http.Error(w, "Unsupported method.", http.StatusMethodNotAllowed)
			return
		}
		s.upload(w, r)
	case http.MethodGet:
		s.download(w, r)
	default:
		http.Error(w, "Unsupported method.", http.StatusMethodNotAllowed)
	}
}

func (s *updateStore) upload(w http.ResponseWriter, r *http.Request) {
	info, ok := updateHeaders(r)
	if !ok {
		http.Error(w, "Invalid update headers.", http.StatusBadRequest)
		return
	}
	if r.ContentLength <= 0 || r.ContentLength > maxAPKSize {
		http.Error(w, "Invalid update size.", http.StatusRequestEntityTooLarge)
		return
	}
	info.Size = r.ContentLength
	if err := s.save(r.Body, info); err != nil {
		http.Error(w, "Invalid update or storage failure.", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func updateHeaders(r *http.Request) (updateInfo, bool) {
	var info updateInfo
	if len(r.Header.Values("Content-Type")) != 1 || r.Header.Get("Content-Type") != apkMediaType || len(r.Header.Values("X-Clock-Version")) != 1 || len(r.Header.Values("X-Clock-SHA256")) != 1 {
		return info, false
	}
	var err error
	info.VersionCode, err = strconv.ParseInt(r.Header.Get("X-Clock-Version"), 10, 32)
	info.SHA256 = r.Header.Get("X-Clock-SHA256")
	return info, err == nil && info.VersionCode > 0 && apkDigest.MatchString(info.SHA256)
}

func (s *updateStore) save(body io.Reader, info updateInfo) error {
	file, err := os.CreateTemp(filepath.Dir(s.path), ".routine-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	header, err := json.Marshal(info)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(file, "%s\n", header); err != nil {
		return err
	}
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(body, maxAPKSize+1))
	if err != nil {
		return err
	}
	if size != info.Size || hex.EncodeToString(hash.Sum(nil)) != info.SHA256 {
		return fmt.Errorf("invalid package")
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}

func (s *updateStore) download(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open(s.path)
	if os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Update unavailable.", 500)
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	header, err := reader.ReadSlice('\n')
	if err != nil || len(header) > 512 {
		http.Error(w, "Update unavailable.", 500)
		return
	}
	var info updateInfo
	if json.Unmarshal(header, &info) != nil {
		http.Error(w, "Update unavailable.", 500)
		return
	}
	if r.URL.Path == "/v1/update" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(info)
		return
	}
	w.Header().Set("Content-Type", apkMediaType)
	if r.URL.Path == "/tablet-update" {
		w.Header().Set("Content-Disposition", `attachment; filename="RoutineClock.apk"`)
	}
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	io.Copy(w, reader)
}
