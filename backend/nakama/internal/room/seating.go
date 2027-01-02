package room

import (
	"fmt"
	"strings"
	"unicode"
)

func validName(s string) bool {
	return len([]rune(s)) >= 1 && len([]rune(s)) <= 18 && strings.IndexFunc(s, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c) && !strings.ContainsRune("_ -", c)
	}) < 0
}

func (r *Room) Find(id string) *Player {
	for _, p := range r.P {
		if p != nil && p.ID == id && id != "" {
			return p
		}
	}
	return nil
}

func (r *Room) CanJoin(id string, seat int) bool {
	if r.Done || id == "" {
		return false
	}
	if p := r.Find(id); p != nil {
		return !p.Expired && (p.Connected || r.Now-p.Offline < 90000)
	}
	if r.Phase != "Lobby" || seat < 0 || seat >= 10 || r.P[seat] != nil {
		return false
	}
	return r.Mode != "Practice" || r.Owner == id
}

func (r *Room) Join(id, name string, seat int) bool {
	if !r.CanJoin(id, seat) {
		return false
	}
	if p := r.Find(id); p != nil {
		p.Connected = true
		return true
	}
	name = strings.TrimSpace(name)
	if !validName(name) {
		name = fmt.Sprintf("Player %d", seat+1)
	}
	r.P[seat] = newPlayer(id, name, seat)
	return true
}

func newPlayer(id, name string, i int) *Player {
	return &Player{
		ID: id, Name: name, Slot: i, Bot: id == "", Connected: id != "", Gold: 400,
		Route: 1, Difficulty: 1, Skills: [2]int{0, 2}, Supply: -1, Hostile: -1,
		Link: -1, Assist: -1, Rally: -1, Help: -1, Swap: -1, Forced: -1, TeamVote: 1,
		Played: map[int]bool{}, Crown: map[int]bool{}, Cool: map[string]int64{},
		Seen: map[string]bool{}, Items: []int{},
	}
}

func (r *Room) Leave(id string) {
	p := r.Find(id)
	if p == nil {
		return
	}
	if r.Phase == "Accept" {
		r.cancelCheck()
	}
	p.Connected = false
	p.Offline = r.Now
	if r.Phase == "Lobby" {
		r.P[p.Slot] = nil
		if id == r.Host {
			r.Host = ""
			for _, q := range r.P {
				if q != nil && q.Connected {
					r.Host = q.ID
					break
				}
			}
		}
	}
	if r.Paused {
		r.Paused = false
	}
}

func (r *Room) move(p *Player, to int) bool {
	if to < 0 || to >= 10 || to == p.Slot {
		return false
	}
	if r.Phase == "Lobby" && r.Mode != "Tournament" && r.Mode != "Ranked" && r.P[to] == nil {
		r.P[p.Slot] = nil
		p.Slot = to
		r.P[to] = p
		return true
	}
	if r.Phase != "Seats" || team(to) != p.Team() {
		return false
	}
	other := r.P[to]
	p.Swap = to
	if other.Bot || other.Swap == p.Slot {
		other.Slot, p.Slot = p.Slot, to
		r.P[other.Slot], r.P[to] = other, p
		other.Swap = -1
		p.Swap = -1
	}
	return true
}

func (r *Room) start(p *Player) bool {
	if r.Phase != "Lobby" || p.ID != r.Host {
		return false
	}
	for i, q := range r.P {
		if q == nil {
			if r.Mode == "Ranked" || r.Mode == "Tournament" {
				return false
			}
			r.P[i] = newPlayer("", "Bot "+Champions[i%5][0], i)
		}
	}
	if r.Mode == "Ranked" || r.Mode == "Tournament" || r.Mode == "Casual" {
		for _, q := range r.P {
			q.Ready = q.Bot
		}
		r.enter("Accept", 15)
	} else {
		r.enter("Seats", 15)
	}
	return true
}
