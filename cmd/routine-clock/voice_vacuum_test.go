package main

import (
	"encoding/json"
	"fmt"
	"github.com/mattyv/nas-search-mcp/internal/routine"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVoiceVacuum(t *testing.T) {
	file := setupDevices(t)
	k := testTablet("vac")
	deviceConfig(t, file, k.line())
	path := os.Getenv("ROUTINE_DB")
	deviceConfig(t, path+".voice.token", strings.Repeat("V", 40))
	dir, err := os.MkdirTemp("", "vac")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "control.sock")
	t.Setenv("ROUTINE_VACUUM_SOCKET", socket)
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	actions := make(chan string, 20)
	robot := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.ContentLength != 0 {
			t.Error("unexpected payload")
		}
		actions <- r.URL.Path
		if r.URL.Path == "/dock" {
			w.WriteHeader(502)
			return
		}
		w.WriteHeader(204)
	}))
	robot.Listener.Close()
	robot.Listener = listener
	robot.Start()
	defer robot.Close()
	worker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/warm" {
			fmt.Fprint(w, `{"state":"connected"}`)
			return
		}
		var req map[string]string
		json.NewDecoder(r.Body).Decode(&req)
		action := "vacuum_start"
		if strings.Contains(req["text"], "dock") {
			action = "vacuum_dock"
		}
		fmt.Fprintf(w, `{"action":%q,"name":"","minutes":0}`, action)
	}))
	defer worker.Close()
	open := func() http.Handler {
		store, err := routine.Open(path, time.Now)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Close() })
		v := newVoice(store, path)
		v.endpoint = worker.URL
		h, err := parentRoutes(store, "https://clock.example", []string{"test@example.invalid"}, "", nil, nil, v)
		if err != nil {
			t.Fatal(err)
		}
		h, err = withTablets(store, h, "", file, nil, v)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	h := open()
	save := func(extra string) {
		w := voicePage(h, "action=save&provider=codex&enabled=on"+extra, "https://clock.example", "test@example.invalid")
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	save("")
	var state struct{ Instance string }
	json.Unmarshal(sendTablet(h, "/v1/offline", "", "Bearer "+k.read).Body.Bytes(), &state)
	send := func(id int, text string) string {
		body := fmt.Sprintf(`{"instance":%q,"commandId":"ac963548-e3e5-4a8c-a419-d2801535fb%02d","expectedRevision":0,"text":%q}`, state.Instance, id, text)
		return tabletResponse(t, h, "/v1/voice", k.write, body, 200)
	}
	const start = "Could you start the robot vacuum, please?"
	send(1, start)
	save("&vacuum=on")
	h = open()
	for i, s := range []string{"Start the TV", "Don't start the vacuum", "start the vacuum in the kitchen", "start the vacuum and unlock the door", "vacuum", "start a vacuum timer"} {
		send(10+i, s)
	}
	if len(actions) != 0 {
		t.Fatal("unapproved movement")
	}
	if reply := send(2, start); !strings.Contains(reply, "cleaning") {
		t.Fatal(reply)
	}
	if len(actions) != 1 || <-actions != "/start" {
		t.Fatal("missing start")
	}
	h = open()
	send(2, start)
	if reply := send(3, "Send the vacuum back to the dock"); !strings.Contains(reply, "confirm") {
		t.Fatal(reply)
	}
	send(3, "Send the vacuum back to the dock")
	save("")
	send(4, start)
	if len(actions) != 1 || <-actions != "/dock" {
		t.Fatal("replayed or wrong movement")
	}
}
