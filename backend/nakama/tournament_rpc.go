package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/json"
	"github.com/heroiclabs/nakama-common/runtime"
	"strings"
	"time"
)

type cupInput struct {
	Action, Code string
	Team, Role   int
}

func cupRPC(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
	var req cupInput
	uid, _ := ctx.Value(runtime.RUNTIME_CTX_USER_ID).(string)
	var name string
	if uid == "" || len(payload) > 1024 || json.Unmarshal([]byte(payload), &req) != nil || db.QueryRowContext(ctx, "SELECT name FROM legenz.profiles WHERE id=$1", uid).Scan(&name) != nil {
		return "", fail("Open the Hall first")
	}
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	cups.Lock()
	for key, c := range cups.all {
		if time.Since(c.updated) > 48*time.Hour {
			delete(cups.all, key)
		}
	}
	if req.Action == "new" {
		var buf [5]byte
		if _, err := rand.Read(buf[:]); err != nil {
			cups.Unlock()
			return "", err
		}
		req.Code = base32.StdEncoding.EncodeToString(buf[:])
		if len(cups.all) >= 128 || cups.all[req.Code] != nil {
			cups.Unlock()
			return "", fail("Cup limit reached")
		}
		cups.all[req.Code] = newCup(req.Code)
	}
	c := cups.all[req.Code]
	if c == nil {
		cups.Unlock()
		return "", fail("Cup code not found")
	}
	c.updated = time.Now()
	if req.Action == "new" || req.Action == "join" {
		if !c.sign(uid, name, req.Team, req.Role) {
			cups.Unlock()
			return "", fail("Seat taken or already registered")
		}
	}
	t, j := c.member(uid)
	if req.Action == "withdraw" && t >= 0 && c.Count < 40 {
		c.members[t][j] = ""
		c.Names[t][j] = ""
		c.Count--
		t = -1
	}
	s := c.current(t)
	if req.Action != "play" {
		out := encode(map[string]any{"Cup": c, "Team": t, "Ready": s != nil})
		cups.Unlock()
		return out, nil
	}
	if s == nil {
		cups.Unlock()
		return "", fail("No series is ready for this team")
	}
	join := Admission{ID: uid, Name: name, Mode: "Tournament", Action: "cup", Seat: s.side(t)*5 + j}
	if s.Room == "" {
		var err error
		s.Room, err = create(ctx, nk, join)
		if err != nil {
			cups.Unlock()
			return "", fail("Unable to open a series room")
		}
	}
	join.Code = s.Room
	mid := findCode(join.Code).ID
	cups.Unlock()
	if mid == "" {
		return "", fail("Waiting for the previous match receipt")
	}
	out, err := nk.MatchSignal(ctx, mid, encode(join))
	if err != nil || out == "" {
		return "", fail("Refresh the bracket and retry")
	}
	return out, nil
}
