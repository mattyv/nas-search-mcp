package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestVoiceRobotOperations(t *testing.T) {
	handler, commands := robotFixture(t)
	cases := []struct{ tool, args, command, expected string }{
		{"status", "{}", "", ""},
		{"rooms", "{}", "", ""},
		{"details", "{}", "", ""},
		{"history", `{"limit":2}`, "", ""},
		{"map", "{}", "", ""},
		{"shortcuts", "{}", "", ""},
		{"options", "{}", "", ""},
		{"buttons", "{}", "", ""},
		{"maps", "{}", "", ""},
		{"room_options", `{"room_name":"KITCHEN"}`, "", ""},
		{"map_elements", "{}", "", ""},
		{"obstacles", "{}", "", ""},
		{"obstacle_photo", `{"index":2}`, "", ""},
		{"control", `{"action":"pause"}`, "/command", `"action":"pause"`},
		{"control", `{"action":"clean_rooms","room_names":["kitchen"]}`, "/command", `"rooms":[3]`},
		{"control", `{"action":"go_to","room_name":"Kitchen"}`, "/command", `"point":[500,1000]`},
		{"settings", `{"room_name":"Kitchen","setting":"room_suction","value":"turbo"}`, "/setting", `"room":3`},
		{"drive", `{"speed":0,"turn":90}`, "/move", `"rotation":90`},
		{"shortcut", `{"shortcut_name":"after dinner","action":"start"}`, "/shortcut", `"id":32`},
		{"set_option", `{"name":"carpet_boost","value":"on"}`, "/set_option", `"value":1`},
		{"press", `{"name":"reset_filter"}`, "/press", `"name":"reset_filter"`},
		{"manage_map", `{"action":"rename","map_id":1,"name":"Upstairs"}`, "/manage_map", `"name":"Upstairs"`},
		{"manage_rooms", `{"action":"rename","name":"Galley","room_names":["Kitchen"]}`, "/manage_rooms", `"rooms":[3]`},
		{"set_room_option", `{"room_name":"Kitchen","name":"mop_pressure","value":"strong"}`, "/set_room_option", `"room":3`},
		{"edit_map", `{"element":"no_go_zones","items":[[0,0,1000,1000]]}`, "/edit_map", `"items":[[0,0,1000,1000]]`},
		{"patrol", `{"points":[[50,50]]}`, "/patrol", `"points":[[50,50]]`},
		{"ignore_obstacle", `{"index":2,"ignore":false}`, "/ignore_obstacle", `"ignore":false`},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			res := voiceRobotRequest(handler, `{"tool":"vacuum_`+tc.tool+`","args":`+tc.args+`}`)
			var out map[string]string
			if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &out) != nil || len(out) != 1 || out["reply"] == "" || strings.Contains(out["reply"], "secret") {
				t.Fatalf("invalid reply %d %s", res.Code, res.Body.String())
			}
			var got string
			select {
			case got = <-commands:
			default:
			}
			if !strings.HasPrefix(got, tc.command+" ") && tc.command != "" || !strings.Contains(got, tc.expected) || tc.command == "" && got != "" || len(commands) != 0 {
				t.Fatalf("unexpected command %q", got)
			}
		})
	}
}

func TestVoiceRobotRejectsAmbiguousAndMalformed(t *testing.T) {
	handler, commands := robotFixture(t)
	t.Setenv("NAS_VACUUM_CAMERA", "false")
	for _, bad := range []string{
		`{"tool":"search","args":{}}`,
		`{"tool":"vacuum_control","args":{"action":"start"},"extra":1}`,
		`{"tool":"search","tool":"vacuum_control","args":{"action":"start"}}`,
		`{"tool":"vacuum_status","args":null}`,
		`{"tool":"vacuum_status","args":{}}{}`,
		`{"tool":"vacuum_status","args":{"other":true}}`,
		`{"tool":"vacuum_map"}`,
		`{"tool":"vacuum_control","args":{"action":"start","action":"dock"}}`,
		`{"tool":"vacuum_control","args":{"Action":"start"}}`,
		`{"tool":"vacuum_control","args":{"action":"start","weird":1}}`,
		`{"tool":"vacuum_control","args":{"action":"start","rooms":null}}`,
		`{"tool":"vacuum_control","args":{"action":"go_to","point":[0]}}`,
		`{"tool":"vacuum_control","args":{"action":"go_to","point":[0,null]}}`,
		`{"tool":"vacuum_control","args":{"action":"go_to","point":[0,0,0]}}`,
		`{"tool":"vacuum_control","args":{"action":"go_to","point":[0,0],"room_name":"Kitchen"}}`,
		`{"tool":"vacuum_control","args":{"action":"clean_rooms","room_names":["unknown"]}}`,
		`{"tool":"vacuum_control","args":{"action":"clean_rooms","room_names":["Hall"]}}`,
		`{"tool":"vacuum_control","args":{"action":"clean_rooms","rooms":[3],"room_names":["Kitchen"]}}`,
		`{"tool":"vacuum_manage_rooms","args":{"action":"hide"}}`,
		`{"tool":"vacuum_shortcut","args":{"action":"delete","id":32,"shortcut_name":"after dinner"}}`,
		`{"tool":"vacuum_edit_map","args":{"element":"no_go_zones"}}`,
		`{"tool":"vacuum_obstacles","args":{}}`,
		`{"tool":"vacuum_obstacle_photo","args":{"index":2}}`,
		`{"tool":"vacuum_ignore_obstacle","args":{"index":2,"ignore":true}}`,
		`{"tool":"vacuum_control","args":{"action":"start"}}` + strings.Repeat(" ", 4096),
	} {
		res := voiceRobotRequest(handler, bad)
		if res.Code != 502 || len(commands) != 0 {
			t.Fatalf("accepted %.160s or sent unexpected commands", bad)
		}
	}
}

func voiceRobotRequest(handler http.Handler, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/operation", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	return w
}

// The only test double is the vendor broker. Use actual typed clients and policy checks.
func robotFixture(t *testing.T, unavailable ...string) (http.Handler, <-chan string) {
	t.Helper()
	path := filepath.Join(filepath.Dir(clockSocketPath(t)), "broker.sock")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	commands := make(chan string, 32)
	broker := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, path := range unavailable {
			if r.URL.Path == path {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		}
		switch r.URL.Path {
		case "/rooms":
			w.Write([]byte(`{"rooms":[{"id":3,"name":"Kitchen","box":[0,0,1000,2000]},{"id":4,"name":"Hall"},{"id":5,"name":"HALL"}],"bounds":[-5000,-5000,5000,5000]}`))
		case "/room_options":
			w.Write([]byte(`{"options":[{"name":"mop_pressure","kind":"select","current":"strong","choices":[{"label":"strong","value":2}]}],"types":[]}`))
		case "/command", "/setting", "/move", "/shortcut", "/set_option", "/press", "/manage_map", "/manage_rooms", "/set_room_option", "/edit_map", "/patrol", "/ignore_obstacle":
			var body json.RawMessage
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error("bad command body")
			}
			commands <- r.URL.Path + " " + string(body)
			w.Write([]byte(`{"accepted":true,"message":"secret vendor text"}`))
		case "/status":
			w.Write([]byte(`{"name":"Robo","connected":true,"state":"charging","battery":87,"docked":true,"error":"","suction":"standard","current_room":"","cleaned_area_m2":0,"cleaning_minutes":0}`))

		case "/details":
			w.Write([]byte(`{"consumables":{"filter":64},"station":{"dust_bag":"installed"},"settings":{"volume":"40"}}`))

		case "/history":
			w.Write([]byte(`{"entries":[{"time":1795000000,"minutes":30,"area_m2":40}]}`))

		case "/obstacles":
			w.Write([]byte(`{"obstacles":[{"index":2,"type":"sock","x":10,"y":20,"confidence":90,"has_photo":true}]}`))

		case "/obstacle_photo":
			var picture bytes.Buffer
			jpeg.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 3, 2)), nil)
			w.Write([]byte(`{"mime_type":"image/jpeg","data":"` + base64.StdEncoding.EncodeToString(picture.Bytes()) + `"}`))

		case "/shortcuts":
			w.Write([]byte(`{"shortcuts":[{"id":32,"name":"After dinner ","running":false,"rooms":["Kitchen"]}]}`))

		case "/options":
			w.Write([]byte(`{"options":[{"name":"carpet_boost","kind":"switch","current":"off","choices":[{"label":"off","value":0},{"label":"on","value":1}]}]}`))

		case "/maps":
			w.Write([]byte(`{"maps":[{"id":1,"name":"Ground","selected":true,"backups":[]}],"temporary_map":false}`))

		case "/map_elements":
			w.Write([]byte(`{"no_go_zones":[[0,0,500,500]]}`))

		case "/buttons":
			w.Write([]byte(`{"buttons":[{"name":"reset_filter","kind":"reset"}]}`))

		case "/map":
			var picture bytes.Buffer
			png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 3, 2)))
			w.Write([]byte(`{"mime_type":"image/png","data":"` + base64.StdEncoding.EncodeToString(picture.Bytes()) + `"}`))
		default:
			t.Errorf("unexpected broker call %s", r.URL.Path)
		}
	})}
	go broker.Serve(listener)
	t.Cleanup(func() { broker.Close() })
	t.Setenv("NAS_VACUUM_ENABLED", "true")
	t.Setenv("NAS_VACUUM_SOCKET", path)
	t.Setenv("NAS_VACUUM_CAMERA", "true")
	client, err := configuredVacuum()
	if err != nil {
		t.Fatal(err)
	}
	return clockVacuumHandler(client), commands
}

func TestVoiceRobotVocabulary(t *testing.T) {
	for _, tc := range []struct {
		name        string
		unavailable []string
		status      int
		want        string
	}{
		{"only names", nil, 200, `{"name":"Robo","shortcuts":["After dinner"],"rooms":["Kitchen","Hall","HALL"]}`},
		{"name only", []string{"/shortcuts", "/rooms"}, 200, `{"name":"Robo","shortcuts":[],"rooms":[]}`},
		{"shortcuts only", []string{"/status", "/rooms"}, 200, `{"name":"","shortcuts":["After dinner"],"rooms":[]}`},
		{"rooms only", []string{"/status", "/shortcuts"}, 200, `{"name":"","shortcuts":[],"rooms":["Kitchen","Hall","HALL"]}`},
		{"unavailable", []string{"/status", "/shortcuts", "/rooms"}, 502, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, commands := robotFixture(t, tc.unavailable...)
			res := httptest.NewRecorder()
			h.ServeHTTP(res, httptest.NewRequest("POST", "/vocabulary", nil))
			if res.Code != tc.status || strings.TrimSpace(res.Body.String()) != tc.want || len(commands) != 0 {
				t.Fatalf("got %d %s and %d commands", res.Code, res.Body.String(), len(commands))
			}
		})
	}
}
