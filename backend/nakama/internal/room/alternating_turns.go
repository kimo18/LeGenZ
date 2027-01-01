package room

import (
	"fmt"
	"legenz/internal/games"
)

func (r *Room) active(d *Duel) *Player { return r.P[d.Seats[d.Holder]] }
func (r *Room) turnTick(d *Duel) {
	p := r.active(d)
	if d.Game == 37 && r.Now >= min(d.Fuse, r.CombatEnd) {
		r.loseTurn(d)
		return
	}
	if d.Game == 30 && d.FlipAt > 0 && r.Now >= d.FlipAt {
		r.nextCards(d)
		return
	}
	if r.Now >= p.Turns.Deadline {
		switch d.Game {
		case 20:
			r.take(d, 1)
		case 30:
			r.nextCards(d)
		case 37:
			r.pass(d, false)
		}
		return
	}
	if d.FlipAt == 0 {
		r.bot(p)
	}
}

func (r *Room) loseTurn(d *Duel) {
	d.Resolved = true
	for t, i := range d.Seats {
		q := &r.P[i].Turns
		q.Finished = true
		q.DoneCount++
		if t != d.Holder {
			q.Score = 1
		}
	}
}

func (r *Room) take(d *Duel, n int) {
	d.Stones -= n
	if d.Stones <= 0 {
		r.loseTurn(d)
		return
	}
	d.Holder = 1 - d.Holder
	for _, i := range d.Seats {
		p := r.P[i]
		p.Turns.Tasks[0] = games.Stones(d.Stones)
		r.begin(p, r.Now)
	}
}

func (r *Room) pass(d *Duel, good bool) {
	if good {
		d.Holder = 1 - d.Holder
	}
	for _, i := range d.Seats {
		r.next(r.P[i], r.Now)
	}
}

func (r *Room) flip(d *Duel, k int) {
	d.Shown[k] = fmt.Sprintf("Pair %d", d.Deck[k]%6+1)
	if len(d.Shown) == 2 {
		d.FlipAt = r.Now + 700
		var first string
		for _, v := range d.Shown {
			if first != "" && first == v {
				r.active(d).Turns.Score++
				for n := range d.Shown {
					d.Removed[n] = true
				}
			}
			first = v
		}
	}
	for _, i := range d.Seats {
		p := r.P[i]
		p.Turns.Tasks[0] = games.Cards(d.Removed, d.Shown)
		r.renew(&p.Turns)
	}
}

func (r *Room) nextCards(d *Duel) {
	d.Turn++
	d.Holder = 1 - d.Holder
	d.FlipAt = 0
	d.Shown = map[int]string{}
	for _, i := range d.Seats {
		p := r.P[i]
		if d.Turn >= 8 || len(d.Removed) == 12 {
			p.Turns.Finished = true
			d.Resolved = true
			continue
		}
		p.Turns.Tasks[0] = games.Cards(d.Removed, d.Shown)
		r.begin(p, r.Now)
	}
}

func (r *Room) landTick(d *Duel) {
	if r.Now >= d.Start+5000*int64(d.Turn+1) {
		a := [2]int{-1, -1}
		for j, i := range d.Seats {
			q := &r.P[i].Turns
			if q.Locked {
				a[j] = q.Move.Picks[0]
			}
		}
		for j, k := range a {
			if k < 0 || k >= 25 {
				continue
			}
			if k == a[1-j] {
				d.Board[k] = 3
			} else {
				d.Board[k] = 1 + j
				r.P[d.Seats[j]].Turns.Score++
			}
		}
		d.Turn++
		for j, i := range d.Seats {
			p := r.P[i]
			if d.Turn == 6 {
				p.Turns.Finished = true
				d.Resolved = true
				continue
			}
			p.Turns.Tasks[0] = games.Territory(d.Board, j)
			r.begin(p, r.Now)
		}
	}
	for _, i := range d.Seats {
		r.bot(r.P[i])
	}
}
