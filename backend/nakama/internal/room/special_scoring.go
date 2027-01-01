package room

import (
	"fmt"
	"legenz/internal/games"
	"strconv"
)

var stakes = []int{0, 25, 75, 200}

func (r *Room) special(p *Player, v *games.Result) bool {
	q := &p.Turns
	d := r.duel(p)
	t := p.Current()
	side := p.Team()
	pick := 0
	if len(q.Move.Picks) > 0 {
		pick = q.Move.Picks[0]
	}
	switch q.Game {
	case 4:
		v.Points *= max(1, 3-int((r.Now-q.Since)/8000))
	case 10:
		if q.Step == 0 {
			n := []int{0, 3, 5, 8, 12, 15}[pick]
			if n == 0 {
				q.Locked = true
				return true
			}
			if n <= d.High || d.Bid[side] >= 2 {
				q.DoneCount--
				return true
			}
			d.High = n
			d.Bidder = side
			d.Bid[side]++
			q.Locked = d.Bid[side] >= 2
			return true
		}
		q.Score = v.Points
		q.Locked = true
		return true
	case 13:
		q.Tries++
		a, b := games.CodeHints(t.Key, q.Move.Picks)
		q.History += fmt.Sprintf("%d%d%d  %d exact • %d displaced\n", q.Move.Picks[0]+1, q.Move.Picks[1]+1, q.Move.Picks[2]+1, a, b)
		if v.Correct {
			q.Score = 6 - q.Tries
		}
		q.Locked = v.Correct || q.Tries == 5
		if !q.Locked {
			r.renew(q)
		}
		return true
	case 14, 18, 51:
		q.Locked = true
		return true
	case 15:
		q.Score = pick
		q.Locked = true
		return true
	case 16:
		if q.Step == 0 {
			d.Bet[side] = pick
			q.Locked = true
			return true
		}
		d.Money[side] = -stakes[d.Bet[side]]
		if v.Correct {
			v.Points = 1 + d.Bet[side]
			d.Money[side] = []int{50, 100, 200, 400}[d.Bet[side]]
		}
	case 20:
		r.take(d, pick+1)
		return true
	case 30:
		r.flip(d, pick)
		return true
	case 31:
		if !v.Correct {
			v.Points = -1
		}
	case 35:
		v.Correct = t.StudyMS > 0 && r.Now-q.Since >= int64(t.StudyMS)
		v.Points = -1
		if v.Correct {
			v.Points = 1
		}
	case 37:
		r.record(p, v.Correct)
		r.pass(d, v.Correct)
		return true
	case 38:
		good := t.Options[pick] == strconv.Itoa(q.Target+1)
		r.record(p, good)
		if !good {
			q.LockedAt = r.Now + 500
			return true
		}
		q.Target++
		q.Score++
		if q.Target == 5 {
			q.Target = 0
			r.next(p, r.Now)
		} else {
			r.renew(q)
		}
		return true
	case 45:
		if q.Step == 0 {
			d.Fake[side] = t.Options[pick]
			q.Locked = true
			return true
		}
		v.Points *= 2
		if d.Fake[1-side] == t.Options[pick] {
			r.enemy(p).Turns.Score++
			r.enemy(p).Decoys++
		}
	case 48:
		if !v.Correct {
			q.Strikes++
			r.renew(q)
			r.notify(p, "Strike • Repeat this stage")
			return true
		}
	}
	return false
}

func (r *Room) renew(q *Run) { r.Serial++; q.ID = strconv.Itoa(r.Serial) }
func (r *Room) resolveSpecial(d *Duel) {
	a, b := r.P[d.Seats[0]], r.P[d.Seats[1]]
	x, y := &a.Turns, &b.Turns
	switch d.Game {
	case 10:
		if d.Bidder < 0 {
			return
		}
		p := r.P[d.Seats[d.Bidder]]
		winner := d.Bidder
		if p.Turns.Score < d.High {
			winner = 1 - winner
		}
		x.Score = 1 - winner
		y.Score = winner
		d.Money[winner] = 400
		x.DoneCount++
		y.DoneCount++
	case 15:
		x.DoneCount++
		y.DoneCount++
		if x.Score == 0 && y.Score == 0 {
			d.Money = [2]int{250, 250}
		} else if x.Score != y.Score {
			d.Money[sideFor(x.Score-y.Score)] = 500
		}
	case 16:
		for i, q := range []*Run{x, y} {
			if !q.Locked && q.Step >= 1 {
				d.Money[i] = -stakes[d.Bet[i]]
			}
		}
	case 48:
		if x.Score == y.Score && x.Strikes != y.Strikes {
			if x.Strikes < y.Strikes {
				x.Score++
			} else {
				y.Score++
			}
		}
	case 51:
		u, _ := games.Amounts(x.Move, 100)
		v, _ := games.Amounts(y.Move, 100)
		x.Score = games.KingdomScore(u, v)
		y.Score = games.KingdomScore(v, u)
	}
}
