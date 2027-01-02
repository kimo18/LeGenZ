package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"encoding/json"
	"fmt"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/room"
	"strings"
	"sync"
	"time"
)

type Admission struct {
	ID, Name, Mode, Code, Action string
	Seat                         int
	Short, Quick                 bool
}

type Ticket struct {
	Match, Code string
	Seat        int
}

type entry struct{ ID, Mode string }

var directory = struct {
	sync.Mutex
	rooms map[string]entry
}{rooms: map[string]entry{}}

func encode(v any) string { raw, _ := json.Marshal(v); return string(raw) }
func fail(s string) error { return runtime.NewError(s, 3) }
func forget(code, id string) {
	directory.Lock()
	defer directory.Unlock()
	if directory.rooms[code].ID == id {
		delete(directory.rooms, code)
	}
}

func findCode(code string) entry {
	directory.Lock()
	defer directory.Unlock()
	return directory.rooms[code]
}

func create(ctx context.Context, nk runtime.NakamaModule, c Admission) (string, error) {
	var key [5]byte
	if _, err := rand.Read(key[:]); err != nil {
		return "", err
	}
	code := base32.StdEncoding.EncodeToString(key[:])
	directory.Lock()
	if _, exists := directory.rooms[code]; exists {
		directory.Unlock()
		return "", fail("Retry creating a room")
	}
	directory.rooms[code] = entry{}
	directory.Unlock()
	id, err := nk.MatchCreate(ctx, "legenz", map[string]interface{}{"config": encode(room.Config{Mode: c.Mode, Owner: c.ID, Code: code, Quick: c.Quick, Short: c.Short})})
	if err != nil {
		forget(code, "")
		return "", err
	}
	directory.Lock()
	directory.rooms[code] = entry{id, c.Mode}
	directory.Unlock()
	return code, nil
}

func roomRPC(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
	var c Admission
	if len(payload) > 1024 || json.Unmarshal([]byte(payload), &c) != nil || c.Seat < 0 || c.Seat > 9 {
		return "", fail("Choose a seat")
	}
	c.ID, _ = ctx.Value(runtime.RUNTIME_CTX_USER_ID).(string)
	if c.ID == "" {
		return "", fail("Sign in first")
	}
	if err := db.QueryRowContext(ctx, "SELECT name FROM legenz.profiles WHERE id=$1", c.ID).Scan(&c.Name); err != nil {
		return "", fail("Set a name in the Hall")
	}
	c.Code = strings.ToUpper(strings.TrimSpace(c.Code))
	social.Lock()
	social.expire(time.Now().Unix())
	a, assigned := social.matches[c.ID]
	group := social.groups[c.ID]
	busy := group != nil && group.pool != ""
	social.Unlock()
	if c.Action == "collect" {
		if !assigned {
			return "", fail("Match assignment expired")
		}
		c.Code = a.code
		c.Seat = a.seat
		c.Mode = "Ranked"
	} else if busy || assigned {
		return "", fail("Cancel your search first")
	} else if c.Action == "create" {
		if c.Mode != "Practice" && c.Mode != "Private" {
			return "", fail("Unknown mode")
		}
	} else if c.Action != "join" && c.Action != "watch" && c.Action != "resume" {
		return "", fail("Unknown room action")
	}
	if c.Action == "create" {
		code, err := create(ctx, nk, c)
		if err != nil {
			logger.Error("create: %v", err)
			return "", fail("Could not start room")
		}
		c.Code = code
	}
	id := findCode(c.Code).ID
	if id == "" {
		return "", fail("Room closed or code unknown")
	}
	out, err := nk.MatchSignal(ctx, id, encode(c))
	if err != nil || out == "" {
		return "", fail(fmt.Sprintf("Seat unavailable in %s. Check the code or try another role.", c.Code))
	}
	if c.Action == "collect" {
		social.Lock()
		if social.matches[c.ID] == a {
			delete(social.matches, c.ID)
		}
		social.Unlock()
	} else if c.Action != "resume" {
		social.Lock()
		social.leave(c.ID)
		social.Unlock()
	}
	return out, nil
}
