package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/room"
	"time"
)

type match struct{}
type reservation struct {
	Admission
	Until int64
}

type live struct {
	r                 *room.Room
	id                string
	tickets           map[string]reservation
	clients, watchers map[string]runtime.Presence
	frames            [][]byte
	settled           bool
	empty, end        int64
	assemblyDeadline  int64
	checked           bool
}

func (*match) MatchInit(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, params map[string]interface{}) (interface{}, int, string) {
	var c room.Config
	raw, _ := params["config"].(string)
	if json.Unmarshal([]byte(raw), &c) != nil {
		return nil, 10, ""
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return nil, 10, ""
	}
	c.Seed = int64(binary.BigEndian.Uint64(b[:]))
	id, _ := ctx.Value(runtime.RUNTIME_CTX_MATCH_ID).(string)
	return &live{r: room.New(c, time.Now().UnixMilli()), id: id, tickets: map[string]reservation{}, clients: map[string]runtime.Presence{}, watchers: map[string]runtime.Presence{}}, 10, ""
}

func (s *live) free(i int, uid string) bool {
	if !s.r.CanJoin(uid, i) {
		return false
	}
	for id, t := range s.tickets {
		if id != uid && t.Seat == i && t.Until > s.r.Now {
			return false
		}
	}
	return true
}

func (*match) MatchSignal(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, data string) (interface{}, string) {
	s := state.(*live)
	r := s.r
	var c Admission
	if json.Unmarshal([]byte(data), &c) != nil || r.Done {
		return state, ""
	}
	if c.Action == "member" {
		if r.Phase == "Lobby" && r.Mode == "Private" && s.clients[c.ID] != nil {
			return state, "yes"
		}
		return state, ""
	}
	if r.Mode == "Ranked" && c.Action == "join" {
		return state, ""
	}
	if p := r.Find(c.ID); p != nil {
		if !r.CanJoin(c.ID, p.Slot) {
			return state, ""
		}
		c.Seat = p.Slot
	} else if c.Action == "watch" {
		if len(s.watchers) >= 10 || r.Mode == "Practice" {
			return state, ""
		}
		c.Seat = -1
	} else {
		if c.Action == "resume" {
			return state, ""
		}
		if r.Mode == "Tournament" && c.Action != "cup" {
			return state, ""
		}
		if r.Mode == "Ranked" && c.Action != "collect" {
			return state, ""
		}
		if !s.free(c.Seat, c.ID) {
			return state, ""
		}
	}
	s.tickets[c.ID] = reservation{c, r.Now + 15000}
	return state, encode(Ticket{s.id, r.Code, c.Seat})
}

func (*match) MatchJoinAttempt(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, p runtime.Presence, meta map[string]string) (interface{}, bool, string) {
	s := state.(*live)
	t, ok := s.tickets[p.GetUserId()]
	if !ok || t.Until < s.r.Now || s.r.Done || t.Seat >= 0 && !s.r.CanJoin(t.ID, t.Seat) {
		return state, false, "Seat expired. Rejoin from the Hall."
	}
	return state, true, ""
}

func (*match) MatchJoin(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, ps []runtime.Presence) interface{} {
	s := state.(*live)
	for _, p := range ps {
		id := p.GetUserId()
		t, ok := s.tickets[id]
		delete(s.tickets, id)
		if !ok {
			d.MatchKick([]runtime.Presence{p})
			continue
		}
		if t.Seat < 0 {
			s.watchers[id] = p
			continue
		}
		if !s.r.Join(id, t.Name, t.Seat) {
			d.MatchKick([]runtime.Presence{p})
			continue
		}
		if old := s.clients[id]; old != nil && old.GetSessionId() != p.GetSessionId() {
			d.MatchKick([]runtime.Presence{old})
		}
		delete(s.watchers, id)
		s.clients[id] = p
		if s.r.Host == "" {
			s.r.Host = id
		}
	}
	return state
}

func (*match) MatchLeave(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, ps []runtime.Presence) interface{} {
	s := state.(*live)
	for _, p := range ps {
		id := p.GetUserId()
		if c := s.clients[id]; c != nil && c.GetSessionId() == p.GetSessionId() {
			s.r.Leave(id)
			delete(s.clients, id)
		}
		if c := s.watchers[id]; c != nil && c.GetSessionId() == p.GetSessionId() {
			delete(s.watchers, id)
		}
	}
	return state
}
