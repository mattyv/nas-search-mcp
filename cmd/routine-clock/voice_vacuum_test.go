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
		if r.URL.Path == "/vocabulary" {
			fmt.Fprint(w, `{"name":"Rover","rooms":["Bathroom"],"shortcuts":["Vacuum and mop after meals ","Mop after meals","Vacuum after meals"]}`)
			return
		}
		if r.URL.Path == "/operation" {
			var op struct {
				Tool string
				Args map[string]any
			}
			if json.NewDecoder(r.Body).Decode(&op) != nil {
				t.Error("invalid operation")
			}
			if op.Tool == "vacuum_shortcut" && (op.Args["action"] != "start" || op.Args["shortcut_name"] != "Vacuum after meals") {
				t.Error(op.Args)
			}
			actions <- op.Tool
			fmt.Fprint(w, `{"reply":"Robot accepted."}`)
			return
		}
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
		switch req["text"] {
		case "Clean the bathroom please", "Ask Rover to clean the bathroom":
			if !strings.Contains(req["vocabulary"], "Bathroom") || !strings.Contains(req["vocabulary"], "Rover") || req["activity"] != "TV" {
				t.Error("missing free speech context")
			}
			fmt.Fprint(w, `{"action":"vacuum","name":"","minutes":0,"tool":"vacuum_control","args":{"action":"clean_rooms","room_names":["Bathroom"]}}`)
			return
		case "Clean the bathroom and change settings":
			fmt.Fprint(w, `{"action":"vacuum","name":"","minutes":0,"tool":"vacuum_settings","args":{"setting":"child_lock","value":"on"}}`)
			return
		case "watch TV":
			fmt.Fprint(w, `{"action":"start","name":"TV","minutes":10}`)
			return
		case "check timer":
			fmt.Fprint(w, `{"action":"query","name":"","minutes":0}`)
			return
		case "Vacuum after meals please", "Get Rover to clean up after meals please", "vacuum unknown":
			fmt.Fprint(w, `{"action":"clarify","name":"","minutes":0}`)
			return
		}
		if req["text"] == "How much battery does the vacuum have?" {
			w.WriteHeader(502)
			return
		}
		if strings.Contains(req["text"], "battery") || strings.Contains(req["text"], "delete") || strings.Contains(req["text"], "files") {
			tool := "vacuum_status"
			args := "{}"
			if strings.Contains(req["text"], "delete") {
				tool = "vacuum_manage_map"
				args = `{"action":"delete","map_id":2}`
			}
			if strings.Contains(req["text"], "files") {
				tool = "search_files"
			}
			if req["text"] == "delete vacuum map two" && req["vacuum"] != "on" {
				t.Error("missing expanded mode")
			}
			fmt.Fprintf(w, `{"action":"vacuum","tool":%q,"args":%s,"name":"","minutes":0}`, tool, args)
			return
		}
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
	revision := 0
	send := func(id int, text string) string {
		body := fmt.Sprintf(`{"instance":%q,"commandId":"ac963548-e3e5-4a8c-a419-d2801535fb%02d","expectedRevision":%d,"text":%q}`, state.Instance, id, revision, text)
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

	save("&vacuum=on")
	send(30, "check vacuum battery")
	save("&vacuum=on&fullVacuum=on")
	h = open()
	send(31, "vacuum search files")
	send(32, "do not delete vacuum map two")
	send(33, "battery")
	if len(actions) != 0 {
		t.Fatal("unexpected vacuum access")
	}
	if reply := send(41, "How much battery does the vacuum have?"); !strings.Contains(reply, "Robot accepted") || len(actions) != 1 || <-actions != "vacuum_status" {
		t.Fatal(reply)
	}
	if reply := send(34, "robot battery"); !strings.Contains(reply, "Robot accepted") || len(actions) != 1 || <-actions != "vacuum_status" {
		t.Fatal(reply)
	}
	if reply := send(35, "delete vacuum map two"); !strings.Contains(strings.ToLower(reply), "confirm vacuum") || len(actions) != 0 {
		t.Fatal(reply)
	}
	send(36, "Confirm vacuum.")
	send(37, "confirm vacuum")
	if len(actions) != 1 || <-actions != "vacuum_manage_map" {
		t.Fatal("missing or duplicate confirmation")
	}
	send(35, "delete vacuum map two")
	send(38, "confirm vacuum")
	send(39, "delete vacuum map two")
	save("&vacuum=on")
	save("&vacuum=on&fullVacuum=on")
	send(40, "confirm vacuum")
	if len(actions) != 0 {
		t.Fatal("replayed or revoked request executed")
	}
	if reply := send(50, "watch TV"); !strings.Contains(reply, "TV") {
		t.Fatal(reply)
	}
	revision = 1
	if reply := send(51, "Vacuum after meals please"); !strings.Contains(reply, "Vacuum after meals") || !strings.Contains(reply, "confirm vacuum") || len(actions) != 0 {
		t.Fatal(reply)
	}
	send(52, "confirm vacuum")
	if len(actions) != 1 || <-actions != "vacuum_shortcut" {
		t.Fatal("missing shortcut")
	}
	if reply := send(53, "Get Rover to clean up after meals please"); !strings.Contains(reply, "mop") || strings.Contains(reply, "timer is running") {
		t.Fatal(reply)
	}
	send(54, "confirm vacuum")
	if reply := send(55, "vacuum unknown"); strings.Contains(reply, "timer is running") {
		t.Fatal(reply)
	}
	if reply := send(56, "How much battery does Rover have?"); !strings.Contains(reply, "Robot accepted") || len(actions) != 1 || <-actions != "vacuum_status" {
		t.Fatal(reply)
	}
	for i, text := range []string{"Clean the bathroom please", "Ask Rover to clean the bathroom"} {
		if reply := send(60+i, text); !strings.Contains(reply, "Robot accepted") || len(actions) != 1 || <-actions != "vacuum_control" {
			t.Fatal(reply)
		}
	}
	send(62, "Clean the bathroom and change settings")
	send(63, "confirm vacuum")
	if len(actions) != 0 {
		t.Fatal("implicit room request allowed a settings change")
	}
	if reply := send(57, "check timer"); !strings.Contains(reply, "TV") {
		t.Fatal(reply)
	}
}

func TestRobotMapPrompt(t *testing.T) {
	for _, n := range []int{0, 10} {
		items := make([]any, n)
		for i := range items {
			items[i] = []int{1000, 2000, 3000, 4000}
		}
		prompt := robotPrompt("vacuum_edit_map", map[string]any{"element": "no_go_zones", "items": items})
		if !validRobotSpeech(prompt) || !strings.Contains(prompt, fmt.Sprintf("replace all no go zones with %d", n)) {
			t.Error(prompt)
		}
	}
}
