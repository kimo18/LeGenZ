package integration

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"legenz/internal/room"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// Run against an isolated Compose project only. This creates test accounts.
func TestCompose(t *testing.T) {
	host := os.Getenv("LEGENZ_TEST_HOST")
	if host == "" {
		t.Skip("set LEGENZ_TEST_HOST to a disposable host")
	}
	if host != "http://caddy:8080" && !strings.HasPrefix(host, "http://127.0.0.1:") {
		t.Fatal("local scratch stack only")
	}
	testWebFiles(t, host)
	size := 1
	switch os.Getenv("LEGENZ_TEST_ROOMS") {
	case "", "1":
	case "10":
		size = 10
	default:
		t.Fatal("choose 1 or 10 rooms")
	}
	var full, done sync.WaitGroup
	full.Add(size)
	done.Add(size)
	for i := range size {
		go func() {
			defer done.Done()
			t.Run(fmt.Sprintf("room_%02d", i+1), func(t *testing.T) {
				runRoom(t, host, i, &full)
			})
		}()
	}
	done.Wait()
	for _, pool := range []string{"Five", "SoloDuo"} {
		t.Run(pool, func(t *testing.T) { rankedMatch(t, host, pool) })
	}
}

func runRoom(t *testing.T, host string, roomIndex int, full *sync.WaitGroup) {
	// Release the other tests even if one room fails during setup.
	ready := false
	defer func() {
		if !ready {
			full.Done()
		}
	}()
	client := http.Client{Timeout: 10 * time.Second}
	post := func(path, auth string, body any) map[string]any {
		data, _ := json.Marshal(body)
		base := host
		// Synthetic players are internal to the disposable test network only.
		if strings.HasPrefix(path, "/v2/account/") {
			base = "http://nakama:7350"
		}
		req, err := http.NewRequest("POST", base+path, bytes.NewBuffer(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", auth)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept-Encoding", "identity")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if encoding := res.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
			t.Fatal("unexpected content encoding for web client", encoding)
		}
		var out map[string]any
		if err = json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != 200 {
			t.Fatal(path, res.Status, err, out["message"])
		}
		return out
	}
	var peers [10]*websocket.Conn
	var code, match string
	run := time.Now().UnixNano()
	for i := range 10 {
		token := post("/v2/account/authenticate/device?create=true", "Basic "+base64.StdEncoding.EncodeToString([]byte("legenz-local:")), map[string]any{"id": fmt.Sprintf("stack-%d-%d-%d", run, roomIndex, i), "vars": map[string]string{"player": fmt.Sprint("Test", i)}})["token"].(string)
		auth := "Bearer " + token
		profile := post("/v2/rpc/hall?unwrap=true", auth, map[string]any{"Action": "save", "Name": fmt.Sprint("Test", i), "Settings": map[string]bool{}})
		if profile["Catalog"] == nil {
			t.Fatal("missing catalog")
		}
		action := "join"
		if i == 0 {
			action = "create"
		}
		ticket := post("/v2/rpc/room?unwrap=true", auth, map[string]any{"Action": action, "Seat": i, "Mode": "Private", "Quick": true, "Code": code})
		if i == 0 {
			code = ticket["Code"].(string)
			match = ticket["Match"].(string)
		}
		if ticket["Match"] != match || match == "" {
			t.Fatal("different rooms")
		}
		ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(host, "http")+"/ws?format=json&token="+token, nil)
		if err != nil {
			t.Fatalf("socket failure for seat %d", i)
		}
		peers[i] = ws
		defer ws.Close()
		if err = ws.WriteJSON(map[string]any{"cid": "1", "match_join": map[string]string{"match_id": match}}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := func(i int, phase string) room.Snapshot {
		ws := peers[i]
		ws.SetReadDeadline(time.Now().Add(20 * time.Second))
		for {
			var m struct {
				Error any `json:"error"`
				Data  struct {
					Payload []byte `json:"data"`
				} `json:"match_data"`
			}
			if err := ws.ReadJSON(&m); err != nil {
				t.Fatal(phase, err)
			}
			if m.Error != nil {
				t.Fatal(m.Error)
			}
			if len(m.Data.Payload) == 0 {
				continue
			}
			var s room.Snapshot
			if err := json.Unmarshal(m.Data.Payload, &s); err != nil {
				t.Fatal(err)
			}
			if s.Code != code {
				t.Fatal("snapshot from a different room")
			}
			if s.Slot != i {
				t.Fatalf("private snapshot went to %d from %d", i, s.Slot)
			}
			if s.Phase == phase && s.Seats[9] != nil {
				return s
			}
		}
	}
	send := func(i int, c room.Command) {
		b, _ := json.Marshal(c)
		if err := peers[i].WriteJSON(map[string]any{"match_data_send": map[string]any{"match_id": match, "op_code": 1, "data": b}}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 10 {
		snapshot(i, "Lobby")
	}
	// No match may start before every test connection has joined a full room.
	ready = true
	full.Done()
	full.Wait()
	begin := time.Now()
	send(0, room.Command{ID: "start", Action: "start"})
	for _, phase := range []string{"Seats", "Bans", "Picks", "Loadout"} {
		snapshot(0, phase)
		send(0, room.Command{ID: phase, Action: "skip"})
	}
	for i := range 10 {
		s := snapshot(i, "Farm")
		if s.Card == nil || len(s.Card.Options) != 4 {
			t.Fatal("farm", i)
		}
		c := room.Command{Action: "answer", ID: "same", Question: s.Question, Picks: []int{0}}
		send(i, c)
		send(i, c)
	}
	for i := range 10 {
		for {
			if snapshot(i, "Farm").Locked {
				break
			}
		}
	}
	t.Logf("ten seats locked their first farm answers in %v from draft start", time.Since(begin))
}
