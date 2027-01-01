package room

import (
	"legenz/internal/games"
	"slices"
)

func (r *Room) legal(role int) []int {
	var ids []int
	for id := 1; id < len(games.Names); id++ {
		if games.Role(id) == role && !r.Banned[id] {
			ids = append(ids, id)
		}
	}
	return ids
}

func (r *Room) draft(p *Player, c Command) bool {
	v := c.Value
	switch r.Phase {
	case "Bans":
		if c.Action != "ban" || v <= 0 || v >= len(games.Names) || p.Ban != 0 {
			return false
		}
		role := games.Role(v)
		if !r.Banned[v] && role != 5 && len(r.legal(role)) <= 3 {
			return false
		}
		p.Ban = v
		r.Banned[v] = true
		return true
	case "Picks":
		if c.Action != "pick" || games.Role(v) != p.Role() || r.Banned[v] {
			return false
		}
		p.Favorite = v
		return true
	case "Loadout":
		switch c.Action {
		case "hero":
			if v >= 0 && v < 3 {
				p.Hero = v
				return true
			}
		case "specialty":
			if v >= 0 && v < 3 {
				p.Specialty = v
				return true
			}
		case "skill":
			if v >= 0 && v < len(Shared) && c.Target >= 0 && c.Target <= 1 && p.Skills[1-c.Target] != v {
				p.Skills[c.Target] = v
				return true
			}
		}
	}
	return false
}

func (r *Room) draw(role int) int {
	ids := r.legal(role)
	if r.Repeat[role] >= 2 {
		ids = slices.DeleteFunc(ids, func(x int) bool { return x == r.Previous[role] })
	}
	roll := r.R.Intn(100)
	a, b := r.P[role].Favorite, r.P[role+5].Favorite
	if roll < 35 && slices.Contains(ids, a) {
		return a
	}
	if roll >= 35 && roll < 70 && slices.Contains(ids, b) {
		return b
	}
	others := slices.DeleteFunc(slices.Clone(ids), func(x int) bool { return x == a || x == b })
	if len(others) == 0 {
		return ids[r.R.Intn(len(ids))]
	}
	return others[r.R.Intn(len(others))]
}

func (r *Room) planNext() {
	r.Partner = PartnerBoard{}
	for i := range r.Next {
		r.Next[i] = r.draw(i)
	}
	for _, p := range r.P {
		p.Help = -1
		p.Retreat = false
		p.Ult = 0
		p.Forced = -1
		p.Overdrive = false
		p.Second = false
		p.Boost = 0
		p.OverHits = 0
		p.Assist = -1
		p.Scout = false
	}
}

func (r *Room) enter(name string, seconds int64) {
	r.Phase = name
	r.End = r.Now + seconds*1000
	if r.Brief() && (name == "Seats" || name == "Bans" || name == "Picks" || name == "Loadout") {
		r.End = r.Now + max(3000, seconds*300)
	}
	for _, p := range r.P {
		if p != nil {
			p.Undo = nil
		}
	}
}
