package googleevents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

const tokenEndpoint = "https://oauth2.googleapis.com/token"
const calendarScope = "https://www.googleapis.com/auth/calendar.events.readonly"
const tokenLimit = 64 << 10

var errGrant = errors.New("calendar authorization failed")

type Grant struct{ ClientID, ClientSecret, RefreshToken, CalendarID string }
type Connection struct {
	mu        sync.Mutex
	path      string
	transport http.RoundTripper
	now       func() time.Time
	token     string
	expiry    time.Time
	grantHash [32]byte
}

func NewConnection(path string) *Connection {
	return &Connection{path: path, transport: http.DefaultTransport, now: time.Now}
}

func (c *Connection) Enabled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := readGrant(c.path)
	return err == nil
}

func (c *Connection) Connect(ctx context.Context, g Grant) error {
	return c.ConnectChecked(ctx, g, nil)
}

func (c *Connection) ConnectChecked(ctx context.Context, g Grant, check func(context.Context, string, string) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !validGrant(g) {
		return errGrant
	}
	token, err := c.exchange(ctx, g)
	if err != nil {
		return err
	}
	if check != nil {
		if err := check(ctx, token.AccessToken, g.CalendarID); err != nil {
			return errGrant
		}
	}
	if token.RefreshToken != "" {
		g.RefreshToken = token.RefreshToken
	}
	if err := writeGrant(c.path, g); err != nil {
		return errGrant
	}
	c.remember(token, g)
	return nil
}

func (c *Connection) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = ""
	c.expiry = time.Time{}
	if _, err := os.Lstat(c.path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return errGrant
	}
	if err := os.Remove(c.path); err != nil {
		return errGrant
	}
	return nil
}

func (c *Connection) Credentials(ctx context.Context) (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	g, err := readGrant(c.path)
	if err != nil {
		return "", "", errGrant
	}
	if c.token != "" && c.grantHash == hashGrant(g) && c.now().Add(time.Minute).Before(c.expiry) {
		return c.token, g.CalendarID, nil
	}
	token, err := c.exchange(ctx, g)
	if err != nil {
		return "", "", err
	}
	if token.RefreshToken != "" && token.RefreshToken != g.RefreshToken {
		g.RefreshToken = token.RefreshToken
		if err := writeGrant(c.path, g); err != nil {
			return "", "", errGrant
		}
	}
	c.remember(token, g)
	return c.token, g.CalendarID, nil
}

func (c *Connection) Invalidate(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == token {
		c.token = ""
		c.expiry = time.Time{}
	}
}

func (c *Connection) remember(t tokenResponse, g Grant) {
	c.grantHash = hashGrant(g)
	c.token = t.AccessToken
	c.expiry = c.now().Add(time.Duration(t.ExpiresIn) * time.Second)
}

func validGrant(g Grant) bool {
	return validSecret(g.ClientID) && validSecret(g.ClientSecret) && validSecret(g.RefreshToken) && validCalendar(g.CalendarID)
}

func validSecret(s string) bool {
	return s != "" && !strings.ContainsRune(s, '\x00') && strings.IndexFunc(s, unicode.IsSpace) < 0
}

func validCalendar(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && !strings.EqualFold(s, "primary") && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00\r\n")
}

func hashGrant(g Grant) [32]byte { data, _ := json.Marshal(g); return sha256.Sum256(data) }

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope"`
}

func (c *Connection) exchange(ctx context.Context, g Grant) (tokenResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	form := url.Values{"client_id": {g.ClientID}, "client_secret": {g.ClientSecret}, "refresh_token": {g.RefreshToken}, "grant_type": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, errGrant
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := http.Client{Transport: c.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return tokenResponse{}, errGrant
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return tokenResponse{}, errGrant
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, tokenLimit+1))
	if err != nil || len(body) > tokenLimit {
		return tokenResponse{}, errGrant
	}
	var t tokenResponse
	if json.Unmarshal(body, &t) != nil || t.AccessToken == "" || strings.ContainsAny(t.AccessToken, " \t\r\n\x00") || t.ExpiresIn <= 0 || t.ExpiresIn > 86400 || t.Scope != calendarScope {
		return tokenResponse{}, errGrant
	}
	if t.RefreshToken != "" && !validSecret(t.RefreshToken) {
		return tokenResponse{}, errGrant
	}
	return t, nil
}

// Storage is a private sidecar; do not follow symlinks or expose OS errors containing paths.
func readGrant(path string) (Grant, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return Grant{}, errGrant
	}
	f, err := os.Open(path)
	if err != nil {
		return Grant{}, errGrant
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return Grant{}, errGrant
	}
	data, err := io.ReadAll(io.LimitReader(f, tokenLimit+1))
	if err != nil || len(data) > tokenLimit {
		return Grant{}, errGrant
	}
	var g Grant
	if json.Unmarshal(data, &g) != nil || !validGrant(g) {
		return Grant{}, errGrant
	}
	return g, nil
}

func writeGrant(path string, g Grant) error {
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return errGrant
		}
	} else if !os.IsNotExist(err) {
		return errGrant
	}
	data, err := json.Marshal(g)
	if err != nil || len(data) > tokenLimit {
		return errGrant
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".calendar-grant-*")
	if err != nil {
		return errGrant
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		return errGrant
	}
	if err = os.Rename(name, path); err != nil {
		return errGrant
	}
	return nil
}
