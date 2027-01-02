package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"legenz/internal/room"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Runs only inside the disposable Compose project.
func rankedMatch(t *testing.T, host, pool string) {
	client := http.Client{Timeout: 10 * time.Second}
	var tokens, tags [10]string
	call := func(i int, api string, fields map[string]any, ok bool) map[string]any {
		path, auth := host+"/v2/rpc/"+api+"?unwrap=true", "Bearer "+tokens[i]
		if api == "device" {
			path = "http://nakama:7350/v2/account/authenticate/device?create=true"
			auth = "Basic " + base64.StdEncoding.EncodeToString([]byte("legenz-local:"))
		}
		payload, _ := json.Marshal(fields)
		req, _ := http.NewRequest("POST", path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", auth)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil || ok != (res.StatusCode == 200) {
			t.Fatalf("%s player %d %v %d %v", api, i, fields, res.StatusCode, out["message"])
		}
		return out
	}
	party := func(i int, action, tag string, ok bool) map[string]any {
		return call(i, "party", map[string]any{"Action": action, "Tag": tag, "Pool": pool}, ok)
	}
	for i := range 10 {
		tokens[i] = call(i, "device", map[string]any{"id": fmt.Sprintf("party-%d-%d", time.Now().UnixNano(), i), "vars": map[string]string{"player": fmt.Sprintf("Player%d", i)}}, true)["token"].(string)
		tags[i] = call(i, "hall", map[string]any{"Action": "save", "Settings": map[string]bool{}}, true)["Profile"].(map[string]any)["Tag"].(string)
		party(i, "poll", "", true)
	}
	call(0, "room", map[string]any{"Action": "queue", "Mode": "Ranked"}, false)
	party(0, "invite", tags[1], false)
	if pool == "Five" {
		party(0, "queue", "", false)
	}
	for _, leader := range []int{0, 5} {
		size := 5
		if pool == "SoloDuo" {
			size = 2
		}
		for i := leader + 1; i < leader+size; i++ {
			for _, pair := range [][2]int{{leader, i}, {i, leader}} {
				call(pair[0], "hall", map[string]any{"Action": "add", "Tag": tags[pair[1]]}, true)
			}
			party(leader, "invite", tags[i], true)
			if len(party(i, "poll", "", true)["Invitations"].([]any)) != 1 {
				t.Fatal("missing invite")
			}
			party(i, "accept", tags[leader], true)
			party(i, "queue", "", false)
		}
		party(leader, "queue", "", true)
	}
	if pool == "SoloDuo" {
		for _, i := range []int{2, 3, 4, 7, 8, 9} {
			party(i, "queue", "", true)
		}
	}
	var peers [10]*websocket.Conn
	var seats [10]int
	match := ""
	for i := range 10 {
		if party(i, "poll", "", true)["Assigned"] != true {
			t.Fatal("not assigned", i)
		}
		ticket := call(i, "room", map[string]any{"Action": "collect", "Seat": 9}, true)
		if i == 0 {
			match = ticket["Match"].(string)
		}
		if ticket["Match"] != match {
			t.Fatal("separate rooms")
		}
		seats[i] = int(ticket["Seat"].(float64))
		ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(host, "http")+"/ws?format=json&token="+tokens[i], nil)
		if err != nil {
			t.Fatal("socket failed")
		}
		peers[i] = ws
		defer ws.Close()
		if err := ws.WriteJSON(map[string]any{"cid": "1", "match_join": map[string]string{"match_id": match}}); err != nil {
			t.Fatal(err)
		}
	}
	if seats[0]/5 != seats[1]/5 || seats[5]/5 != seats[6]/5 {
		t.Fatal("duo split", seats)
	}
	if pool == "Five" {
		for i, v := range seats {
			if i/5 != v/5 {
				t.Fatal("full party split")
			}
		}
	}
	wait := func(i int, phase string) {
		ws := peers[i]
		ws.SetReadDeadline(time.Now().Add(10 * time.Second))
		for {
			var msg struct {
				Data struct {
					Body []byte `json:"data"`
				} `json:"match_data"`
			}
			if err := ws.ReadJSON(&msg); err != nil {
				t.Fatal(phase, i, err)
			}
			var snap room.Snapshot
			if json.Unmarshal(msg.Data.Body, &snap) == nil && snap.Phase == phase {
				if snap.Slot != seats[i] || snap.Mode != "Ranked" {
					t.Fatal("wrong seat")
				}
				return
			}
		}
	}
	for i, ws := range peers {
		wait(i, "Accept")
		data, _ := json.Marshal(room.Command{ID: "confirm", Action: "accept"})
		if err := ws.WriteJSON(map[string]any{"match_data_send": map[string]any{"match_id": match, "op_code": 1, "data": data}}); err != nil {
			t.Fatal(err)
		}
	}
	wait(0, "Seats")
}
