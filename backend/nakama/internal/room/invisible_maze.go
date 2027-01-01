package room

import (
	"fmt"
	"legenz/internal/games"
	"strconv"
	"strings"
)

func (r *Room) mazeStep(p *Player, m games.Move) bool {
	q := &p.Turns
	// The bot takes a complete route. Humans receive an updated cursor only.
	if (p.Bot || !p.Connected) && len(m.Picks) > 1 {
		v, ok := p.Current().Grade(m)
		if !ok {
			return false
		}
		q.Locked = true
		q.DoneCount++
		q.Score = v.Points
		return true
	}
	if len(m.Picks) != 1 {
		return false
	}
	k := m.Picks[0]
	prev := q.Target
	if k < 0 || k >= 25 || !((k/5 == prev/5 && (k == prev+1 || k == prev-1)) || k == prev+5 || k == prev-5) {
		return false
	}
	q.DoneCount++
	if strings.Contains(" "+p.Current().Study+" ", " "+strconv.Itoa(k+1)+" ") {
		q.Strikes++
		r.notify(p, "Wall • One strike")
	} else {
		q.Target = k
	}
	q.History = fmt.Sprintf("%d strikes", q.Strikes)
	if q.Target == 24 {
		q.Locked = true
		q.Score = max(1, 150-q.Strikes)
		q.Correct = true
	}
	r.renew(q)
	return true
}
