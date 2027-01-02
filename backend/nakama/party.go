package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/heroiclabs/nakama-common/runtime"
	"legenz/internal/records"
	"slices"
	"sync"
	"time"
)

type party struct {
	ids  []string
	pool string
}
type participant struct {
	Name, Tag string
}
type invitation struct {
	group *party
	until int64
}
type assignment struct {
	code  string
	seat  int
	until int64
}
type socialState struct {
	sync.Mutex
	seen    map[string]int64
	users   map[string]participant
	groups  map[string]*party
	invites map[string]map[string]invitation
	waiting []*party
	matches map[string]assignment
}

func newSocial() *socialState {
	return &socialState{seen: map[string]int64{}, users: map[string]participant{}, groups: map[string]*party{}, invites: map[string]map[string]invitation{}, matches: map[string]assignment{}}
}

var social = newSocial()

func (s *socialState) cancel(p *party) {
	if p == nil {
		return
	}
	p.pool = ""
	s.waiting = slices.DeleteFunc(s.waiting, func(q *party) bool { return p == q })
}

func (s *socialState) leave(id string) {
	p := s.groups[id]
	if p != nil {
		s.cancel(p)
		p.ids = slices.DeleteFunc(p.ids, func(x string) bool { return x == id })
		delete(s.groups, id)
	}
	delete(s.invites, id)
	delete(s.seen, id)
	delete(s.users, id)
}
func (s *socialState) expire(now int64) {
	for id, t := range s.seen {
		if now-t > 25 {
			s.leave(id)
		}
	}
	for id, a := range s.matches {
		if now >= a.until {
			delete(s.matches, id)
		}
	}
	for _, list := range s.invites {
		for leader, v := range list {
			if now >= v.until || s.groups[leader] != v.group || v.group.ids[0] != leader || v.group.pool != "" {
				delete(list, leader)
			}
		}
	}
}

func (s *socialState) change(uid, action, target, pool string, now int64) error {
	p := s.groups[uid]
	switch action {
	case "poll":
		return nil
	case "leave":
		s.leave(uid)
		return nil
	case "cancel":
		s.cancel(p)
		return nil
	case "decline":
		delete(s.invites[uid], target)
		return nil
	case "invite":
		if uid == target || target == "" || s.groups[target] == nil || len(s.groups[target].ids) > 1 || s.groups[target].pool != "" {
			return fail("Choose an available friend in the Hall")
		}
		if p.ids[0] != uid || p.pool != "" || len(p.ids) >= 5 {
			return fail("Only the leader of an open party can invite")
		}
		if s.invites[target] == nil {
			s.invites[target] = map[string]invitation{}
		}
		s.invites[target][uid] = invitation{p, now + 90}
	case "accept":
		invite, ok := s.invites[uid][target]
		if !ok || len(p.ids) != 1 || p.pool != "" || len(invite.group.ids) >= 5 || invite.group.pool != "" {
			return fail("Invitation is no longer available")
		}
		invite.group.ids = append(invite.group.ids, uid)
		s.groups[uid] = invite.group
		delete(s.invites, uid)
	case "queue":
		if p.ids[0] != uid || p.pool != "" {
			return fail("Only the party leader can start a search")
		}
		if !eligible(pool, len(p.ids)) {
			return fail("Ranked needs five players. Solo/Duo needs one or two.")
		}
		p.pool = pool
		s.waiting = append(s.waiting, p)
	default:
		return fail("Unknown party action")
	}
	return nil
}

func (s *socialState) status(ctx context.Context, nk runtime.NakamaModule, uid, action, target, pool string, me participant, friends []records.Friend, now int64) (string, error) {
	s.Lock()
	defer s.Unlock()
	s.expire(now)
	if a, ok := s.matches[uid]; ok {
		return encode(map[string]any{"Assigned": true, "Code": a.code}), nil
	}
	s.users[uid] = me
	s.seen[uid] = now
	if s.groups[uid] == nil {
		s.groups[uid] = &party{ids: []string{uid}}
	}
	if err := s.change(uid, action, target, pool, now); err != nil {
		return "", err
	}
	if action == "leave" {
		return "{}", nil
	}
	p := s.groups[uid]
	if action == "queue" {
		groups := lineup(s.waiting, pool)
		if len(groups) > 0 {
			code, err := create(ctx, nk, Admission{ID: groups[0].ids[0], Mode: "Ranked"})
			if err != nil {
				s.cancel(p)
				return "", fail("Could not open ranked room")
			}
			seat := 0
			for _, group := range groups {
				s.cancel(group)
				for _, id := range group.ids {
					s.matches[id] = assignment{code, seat, now + 30}
					delete(s.groups, id)
					delete(s.invites, id)
					seat++
				}
			}
			if _, ok := s.matches[uid]; ok {
				return encode(map[string]any{"Assigned": true, "Code": code}), nil
			}
		}
	}
	members := []participant{}
	for _, id := range p.ids {
		members = append(members, s.users[id])
	}
	invites := []participant{}
	for leader := range s.invites[uid] {
		invites = append(invites, s.users[leader])
	}
	count := 0
	for _, q := range s.waiting {
		if q.pool == p.pool {
			count += len(q.ids)
		}
	}
	return encode(map[string]any{"Members": members, "Leader": p.ids[0] == uid, "Invitations": invites, "Pool": p.pool, "Waiting": count, "Friends": friends}), nil
}

func partyRPC(ctx context.Context, l runtime.Logger, db *sql.DB, nk runtime.NakamaModule, raw string) (string, error) {
	uid, _ := ctx.Value(runtime.RUNTIME_CTX_USER_ID).(string)
	var q struct{ Action, Tag, Pool string }
	if uid == "" || len(raw) > 512 || json.Unmarshal([]byte(raw), &q) != nil {
		return "", fail("Invalid party request")
	}
	var me participant
	if db.QueryRowContext(ctx, "SELECT name,tag FROM legenz.profiles WHERE id=$1", uid).Scan(&me.Name, &me.Tag) != nil {
		return "", fail("Sign in first")
	}
	friends, ids, err := friendRoster(ctx, db, nk, uid)
	if err != nil {
		return "", err
	}
	target := ""
	for i, f := range friends {
		if f.Tag == q.Tag && f.State == 0 {
			target = ids[i]
		}
	}
	if (q.Action == "invite" || q.Action == "accept") && target == "" {
		return "", fail("Only confirmed friends can form a party")
	}
	return social.status(ctx, nk, uid, q.Action, target, q.Pool, me, friends, time.Now().Unix())
}
