package room

import (
	"fmt"
	"legenz/internal/games"
	"math/rand"
)

func (r *Room) startDuels() {
	r.Partner.Enabled = r.Partner.Volunteers[0] && r.Partner.Volunteers[1] && r.pairingAllowed()
	r.enter("Duel", 40)
	r.Event = ""
	r.Notice = "Five duels • One clock"
	r.CombatEnd = r.End
	if r.Minute >= 30 {
		r.CombatEnd -= 8000
		r.Notice = "Overtime • No repairs"
	}
	for role, id := range r.Next {
		r.Pair[role] = Duel{Seats: [2]int{role, role + 5}, Game: id, Start: r.Now}
	}
	for t := 0; t < 2; t++ {
		s := r.P[t*5+1]
		if s.Forced >= 0 {
			i := s.Forced
			d, b := &r.Pair[1], &r.Pair[i]
			d.Seats[1-t], b.Seats[1-t] = b.Seats[1-t], d.Seats[1-t]
			b.Game = 17
			break
		}
	}
	for role := range r.Pair {
		d := &r.Pair[role]
		a, b := r.P[d.Seats[0]], r.P[d.Seats[1]]
		if role == 1 && (a.Help >= 0 || b.Help >= 0 || r.Partner.Enabled) {
			d.Solo = true
			d.Game = 17
		}
		if a.Ult > 0 && a.Role() == 2 {
			d.Game = a.Ult
		} else if b.Ult > 0 && b.Role() == 2 {
			d.Game = b.Ult
		}
		if a.Ult > 0 && a.Role() == 3 || b.Ult > 0 && b.Role() == 3 {
			d.Game = 31
		}
		if d.Game == r.Previous[role] {
			r.Repeat[role]++
		} else {
			r.Previous[role] = d.Game
			r.Repeat[role] = 1
		}
		r.Rounds[role]++
		d.Holder = r.Opening[role] % 2
		if d.Game == 20 || d.Game == 30 || d.Game == 37 {
			r.Opening[role]++
		}
		d.Stones = 8
		d.Bidder = -1
		d.Fuse = r.Now + 20000 + int64(r.R.Intn(20001))
		d.Board = make([]int, 25)
		d.Board[0] = 1
		d.Board[24] = 2
		if d.Game == 30 {
			d.Deck = r.R.Perm(12)
			d.Removed = map[int]bool{}
			d.Shown = map[int]string{}
		}
		seed := r.R.Int63()
		for _, p := range []*Player{a, b} {
			deck := rand.New(rand.NewSource(seed))
			tasks := games.Set(deck, d.Game)
			if d.Game == 18 {
				tasks = []games.Task{games.Territory(d.Board, p.Team())}
			}
			if d.Game == 30 {
				tasks = []games.Task{games.Cards(d.Removed, d.Shown)}
			}
			if (a.Role() == 2 && a.Ult > 0 || b.Role() == 2 && b.Ult > 0) && d.Game >= 5 && d.Game <= 8 {
				tasks = games.Quiz(deck, d.Game, 5)
			}
			limit := r.CombatEnd
			if d.Game == 31 || d.Game == 38 {
				limit = min(limit, r.Now+20000)
				if d.Game == 31 && (a.Ult > 0 || b.Ult > 0) {
					limit = min(limit, r.Now+15000)
				}
			}
			p.Turns = Run{Game: d.Game, Tasks: tasks, Limit: limit}
			p.Feedback = ""
			if p.Help >= 0 || p.Retreat || role == 1 && r.Partner.Enabled {
				p.Turns.Finished = true
				continue
			}
			r.begin(p, r.Now)
		}
	}
}

func (r *Room) duel(p *Player) *Duel {
	for i := range r.Pair {
		if r.Pair[i].Seats[p.Team()] == p.Slot {
			return &r.Pair[i]
		}
	}
	panic("unassigned seat")
}

func (r *Room) allowed(p *Player) bool {
	d := r.duel(p)
	if d.Resolved {
		return false
	}
	switch d.Game {
	case 20, 30, 37:
		return d.Holder == p.Team() && d.FlipAt == 0
	case 10:
		return p.Turns.Step == 0 || d.Bidder == p.Team()
	}
	return true
}

func (r *Room) stepDuels() {
	for i := range r.Pair {
		d := &r.Pair[i]
		a, b := r.P[d.Seats[0]], r.P[d.Seats[1]]
		if r.extras(d, a, b) {
			continue
		}
		if d.Resolved {
			continue
		}
		if d.Game == 20 || d.Game == 30 || d.Game == 37 {
			r.turnTick(d)
			continue
		}
		if d.Game == 18 {
			r.landTick(d)
			continue
		}
		if (d.Game == 14 || d.Game == 45 || d.Game == 10) && a.Turns.Step == 0 && b.Turns.Step == 0 && r.Now >= a.Turns.Deadline {
			r.prepareSecond(d, a, b)
		}
		for _, p := range []*Player{a, b} {
			q := &p.Turns
			t := p.Current()
			if t == nil {
				continue
			}
			if r.Now >= q.Deadline {
				if q.Game == 35 && !q.Locked && t.StudyMS == 0 {
					q.Score++
					q.DoneCount++
				}
				if q.Game == 14 {
					r.empireTurn(p)
				}
				r.next(p, q.Deadline)
			}
			r.bot(p)
		}
	}
}

func (r *Room) prepareSecond(d *Duel, a, b *Player) {
	for _, p := range []*Player{a, b} {
		q := &p.Turns
		o := r.enemy(p)
		if len(q.Tasks) < 2 {
			continue
		}
		switch d.Game {
		case 10:
			if d.Bidder != p.Team() {
				q.Finished = true
			} else {
				q.Tasks[1].Prompt = fmt.Sprintf("Name %d different African countries. Separate them with commas.", d.High)
			}
		case 45:
			fake := d.Fake[o.Team()]
			if fake != "" {
				games.Plant(&q.Tasks[1], fake)
			}
		}
	}
}

func (r *Room) empireTurn(p *Player) {
	q := &p.Turns
	o := &r.enemy(p).Turns
	// Both allocations are scored before either player advances.
	if p.Team() != 0 || q.Step != o.Step {
		return
	}
	a, _ := games.Amounts(q.Move, q.Tasks[q.Step].Budget)
	b, _ := games.Amounts(o.Move, o.Tasks[o.Step].Budget)
	x, nextA := games.EmpireScore(a, b)
	y, nextB := games.EmpireScore(b, a)
	q.Score += x
	o.Score += y
	if q.Step == 0 {
		q.Tasks[1] = games.Empire(nextA)
		o.Tasks[1] = games.Empire(nextB)
	}
}
