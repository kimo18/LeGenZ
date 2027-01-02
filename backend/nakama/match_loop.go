package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/records"
	"legenz/internal/room"
	"time"
)

func (*match) MatchLoop(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, messages []runtime.MatchData) interface{} {
	s := state.(*live)
	r := s.r
	now := time.Now().UnixMilli()
	for id, t := range s.tickets {
		if t.Until < r.Now {
			delete(s.tickets, id)
		}
	}
	if len(s.clients) == 0 {
		if s.empty == 0 {
			s.empty = now
		}
		if now-s.empty > 95000 && !r.Done {
			forget(r.Code, s.id)
			cupResult(r, false)
			return nil
		}
	} else {
		s.empty = 0
	}
	count := map[string]int{}
	for _, msg := range messages {
		uid := msg.GetUserId()
		p := s.clients[uid]
		if p == nil || p.GetSessionId() != msg.GetSessionId() || msg.GetOpCode() != 1 || len(msg.GetData()) > 2048 || count[uid] >= 8 {
			continue
		}
		count[uid]++
		var c room.Command
		if json.Unmarshal(msg.GetData(), &c) != nil {
			continue
		}
		r.Advance(min(now, msg.GetReceiveTime()))
		r.Apply(uid, c)
	}
	r.Advance(now)
	if r.Mode == "Ranked" && r.Phase == "Lobby" {
		if s.assemblyDeadline == 0 {
			s.assemblyDeadline = now + 35000
		}
		if s.checked || now >= s.assemblyDeadline {
			d.BroadcastMessage(3, []byte(`{"Phase":"Removed"}`), nil, nil, true)
			forget(r.Code, s.id)
			return nil
		}
		if len(s.clients) == 10 {
			r.Apply(r.Host, room.Command{ID: "auto-ready", Action: "start"})
		}
	}
	if r.Mode == "Ranked" && r.Phase == "Accept" {
		s.checked = true
	}
	if r.Done {
		if s.end == 0 {
			s.end = now
			forget(r.Code, s.id)
		}
		if !s.settled && (tick%10 == 0 || s.end == now) {
			if err := records.Settle(ctx, db, s.id, r); err != nil {
				l.Error("receipt %s: %v", s.id, err)
			} else {
				s.settled = true
				cupResult(r, true)
			}
		}
		if now-s.end > 90000 && (s.settled || now-s.end > 300000) {
			if !s.settled {
				cupResult(r, false)
			}
			return nil
		}
	}
	for id, peer := range s.clients {
		if r.Find(id) == nil {
			d.BroadcastMessage(3, []byte(`{"Phase":"Removed"}`), []runtime.Presence{peer}, nil, true)
			delete(s.clients, id)
			d.MatchKick([]runtime.Presence{peer})
		}
	}
	if tick%2 == 0 || len(messages) > 0 {
		for id, p := range s.clients {
			if member := r.Find(id); member != nil {
				v := r.View(member)
				if r.Done && !s.settled {
					v.Note = "Saving result…"
				}
				data, _ := json.Marshal(v)
				if err := d.BroadcastMessage(2, data, []runtime.Presence{p}, nil, true); err != nil {
					l.Warn("snapshot delivery failed: %v", err)
				}
			}
		}
	}
	if tick%10 == 0 {
		frame := map[string]any{"Phase": "Spectator", "Stage": r.Phase, "Code": r.Code, "Clock": r.Elapsed(), "Notice": r.Notice, "HP": [2][4]int{r.S[0].HP, r.S[1].HP}, "Winner": r.Winner}
		raw, _ := json.Marshal(frame)
		s.frames = append(s.frames, raw)
		if len(s.frames) > 10 {
			raw = s.frames[0]
			s.frames = s.frames[1:]
		} else {
			raw = []byte(`{"Phase":"Spectator","Stage":"Buffering"}`)
		}
		for _, p := range s.watchers {
			d.BroadcastMessage(2, raw, []runtime.Presence{p}, nil, true)
		}
	}
	return state
}

func (*match) MatchTerminate(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, d runtime.MatchDispatcher, tick int64, state interface{}, seconds int) interface{} {
	s := state.(*live)
	forget(s.r.Code, s.id)
	if s.r.Done && !s.settled {
		if err := records.Settle(ctx, db, s.id, s.r); err != nil {
			l.Error("final receipt: %v", err)
		}
	}
	return nil
}
