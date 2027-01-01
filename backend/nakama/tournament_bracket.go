package main

import (
	"legenz/internal/room"
	"sync"
	"time"
)

type Series struct {
	Teams  [2]int
	Wins   [2]int
	Winner int
	Room   string
}

type Cup struct {
	Code          string
	Names         [8][5]string
	Matches       [7]Series
	Winner, Count int
	members       [8][5]string
	updated       time.Time
}

var cups = struct {
	sync.Mutex
	all map[string]*Cup
}{all: map[string]*Cup{}}

func newCup(code string) *Cup {
	c := &Cup{Code: code, Winner: -1, updated: time.Now()}
	for i := range c.Matches {
		c.Matches[i] = Series{Winner: -1, Teams: [2]int{-1, -1}}
		if i < 4 {
			c.Matches[i].Teams = [2]int{2 * i, 2*i + 1}
		}
	}
	return c
}

func (c *Cup) member(id string) (int, int) {
	for t, a := range c.members {
		for j, v := range a {
			if v == id && id != "" {
				return t, j
			}
		}
	}
	return -1, -1
}

func (c *Cup) sign(id, name string, t, j int) bool {
	if t < 0 || t >= 8 || j < 0 || j >= 5 || id == "" || c.Count >= 40 || c.members[t][j] != "" {
		return false
	}
	if team, _ := c.member(id); team >= 0 {
		return false
	}
	c.members[t][j] = id
	c.Names[t][j] = name
	c.Count++
	return true
}

func (c *Cup) current(t int) *Series {
	if t < 0 || c.Count < 40 {
		return nil
	}
	for i := range c.Matches {
		s := &c.Matches[i]
		if s.Winner < 0 && s.Teams[0] >= 0 && s.Teams[1] >= 0 && (s.Teams[0] == t || s.Teams[1] == t) {
			return s
		}
	}
	return nil
}

func (s *Series) side(t int) int {
	blue := (s.Wins[0] + s.Wins[1]) % 2
	if s.Teams[blue] == t {
		return 0
	}
	return 1
}

func (c *Cup) record(code string, winner int) bool {
	if code == "" {
		return false
	}
	for i := range c.Matches {
		s := &c.Matches[i]
		if s.Room != code {
			continue
		}
		s.Room = ""
		c.updated = time.Now()
		if winner < 0 {
			return true
		}
		idx := (winner + s.Wins[0] + s.Wins[1]) % 2
		s.Wins[idx]++
		if s.Wins[idx] == 2 {
			s.Winner = s.Teams[idx]
			if i == 6 {
				c.Winner = s.Winner
			} else {
				c.Matches[4+i/2].Teams[i%2] = s.Winner
			}
		}
		return true
	}
	return false
}

func cupResult(r *room.Room, settled bool) {
	if r.Mode != "Tournament" {
		return
	}
	cups.Lock()
	defer cups.Unlock()
	w := -1
	if settled {
		w = r.Winner
	}
	for _, c := range cups.all {
		if c.record(r.Code, w) {
			return
		}
	}
}
