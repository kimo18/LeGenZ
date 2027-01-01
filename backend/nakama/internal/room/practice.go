package room

import "legenz/internal/games"

func (r *Room) practice(p *Player, c Command) bool {
	if r.Mode != "Practice" || r.Start <= 0 || r.Final {
		return false
	}
	switch c.Action {
	case "practice_reset":
		p.Cool = map[string]int64{}
		p.XP = 1350
		p.Gold = 20000
		r.notify(p, "Practice • Cooldowns reset, level and wallet refilled")
		return true
	case "practice_repeat":
		if r.Phase != "Duel" || p.Turns.Game < 1 {
			return false
		}
		for i, d := range r.Pair {
			r.Next[i] = d.Game
		}
		for _, pl := range r.P {
			pl.Saved = nil
			pl.Bonus = ""
		}
		r.startDuels()
		return true
	case "practice_game":
		if games.Role(c.Value) != p.Role() || r.Banned[c.Value] || r.Phase != "Farm" && r.Phase != "Plan" {
			return false
		}
		r.Next[p.Role()] = c.Value
		r.notify(p, "Next • "+games.Names[c.Value])
		return true
	case "practice_skip":
		if r.Phase == "Farm" || r.Phase == "Plan" {
			r.transition()
			return true
		}
	}
	return false
}
