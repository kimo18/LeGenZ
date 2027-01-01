package room

import "legenz/internal/games"

// Reserve an optional five-second slot only when the main board has closed.
// Keep its sealed moves separate from the bonus so overwriting a score is impossible.
func (r *Room) extras(d *Duel, a, b *Player) bool {
	if d.BonusStarted {
		for _, p := range []*Player{a, b} {
			if p.Saved == nil {
				continue
			}
			if r.Now >= p.Turns.Deadline {
				correct := p.Turns.Correct
				p.Turns = *p.Saved
				p.Saved = nil
				if correct && p.Bonus == "Phoenix Feather" {
					p.Turns.Score = r.enemy(p).Turns.Score + 1
					p.Turns.DoneCount++
				}
				p.Bonus = ""
			} else {
				r.bot(p)
			}
		}
		return true
	}
	if !a.Turns.Finished || !b.Turns.Finished || r.End-r.Now < 5000 || d.Solo || a.Retreat || b.Retreat {
		return false
	}
	d.BonusStarted = true
	for _, p := range []*Player{a, b} {
		o := r.enemy(p)
		if p.owns(18) && !p.Feather && !restricted(d.Game) && p.Turns.Score < o.Turns.Score {
			p.Feather = true
			p.Bonus = "Phoenix Feather"
		} else if r.Side(p).Titan > r.Now {
			p.Bonus = "Titan farm"
		} else {
			continue
		}
		saved := p.Turns
		p.Saved = &saved
		p.Turns = Run{Tasks: []games.Task{games.Farm(r.R, 2)}, Limit: r.Now + 5000, IsFarm: p.Bonus == "Titan farm"}
		r.begin(p, r.Now)
		r.notify(p, p.Bonus+" • One extra question")
	}
	return true
}
