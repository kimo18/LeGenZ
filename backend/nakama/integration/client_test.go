package integration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/gorilla/websocket"
	"legenz/internal/room"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// This test-only loopback peer speaks the Nakama JSON envelopes used by Godot.
// It runs a real authoritative Room without running the Nakama binary.
func TestGodotWire(t *testing.T) {
	exe, project := os.Getenv("GODOT_BIN"), os.Getenv("GODOT_PROJECT")
	if exe == "" || project == "" {
		t.Skip("set GODOT_BIN and GODOT_PROJECT")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/account/login", func(w http.ResponseWriter, q *http.Request) {
		var input map[string]string
		if json.NewDecoder(q.Body).Decode(&input) != nil || input["username"] != "WireCheck" || input["password"] == "" {
			t.Error("bad sign-in")
		}
		w.Write([]byte(`{"token":"test","username":"WireCheck"}`))
	})
	mux.HandleFunc("/v2/rpc/hall", func(w http.ResponseWriter, q *http.Request) {
		if q.Header.Get("Authorization") != "Bearer test" || q.URL.Query().Get("unwrap") != "true" {
			t.Error("RPC authentication")
		}
		json.NewEncoder(w).Encode(map[string]any{"Profile": map[string]any{"Tag": "0000#01"}, "Catalog": room.Catalog()})
	})
	mux.HandleFunc("/v2/rpc/room", func(w http.ResponseWriter, q *http.Request) {
		w.Write([]byte(`{"Match":"test.local","Code":"TEST","Seat":2}`))
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Query().Get("token") != "test" {
			t.Error("token")
		}
		u := websocket.Upgrader{}
		ws, err := u.Upgrade(w, q, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		var msg map[string]json.RawMessage
		if ws.ReadJSON(&msg) != nil || msg["match_join"] == nil {
			t.Error("join")
			return
		}
		r := room.New(room.Config{Owner: "a", Mode: "Practice", Seed: 42, Code: "TEST"}, 0)
		r.Join("a", "Test", 2)
		p := r.P[2]
		for range 8 {
			data, _ := json.Marshal(r.View(p))
			if err = ws.WriteJSON(map[string]any{"match_data": map[string]any{"match_id": "test.local", "op_code": "2", "data": data}}); err != nil {
				return
			}
			if p.Turns.Locked {
				time.Sleep(time.Millisecond * 300)
				return
			}
			var packet struct {
				Send struct {
					Data string `json:"data"`
				} `json:"match_data_send"`
			}
			if err = ws.ReadJSON(&packet); err != nil {
				t.Error(err)
				return
			}
			raw, err := base64.StdEncoding.DecodeString(packet.Send.Data)
			if err != nil {
				t.Error(err)
				return
			}
			var c room.Command
			if json.Unmarshal(raw, &c) != nil || !r.Apply("a", c) {
				t.Errorf("bad input %s", raw)
				return
			}
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "--headless", "--path", project, "res://tests/wire.tscn", "--", "--profile=integration", "--url="+server.URL)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "WIRE PASS") || strings.Contains(string(output), "ERROR:") {
		t.Fatal(string(output), err)
	}
}
