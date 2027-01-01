package room

import (
	"fmt"
	"legenz/internal/games"
)

func (r *Room) settleDuels() {
	var hits []Hit
	for role := range r.Pair {
		d := &r.Pair[role]
		a, b := r.P[d.Seats[0]], r.P[d.Seats[1]]
		if d.Solo && r.Partner.Enabled {
			for _, p := range []*Player{a, b} {
				p.Last = "Partner • " + games.Names[r.Pair[4].Game]
			}
			continue
		}
		if d.Solo {
			for _, p := range []*Player{a, b} {
				if p.Help >= 0 {
					p.Last = "Assisting " + Roles[p.Help]
					continue
				}
				p.Last = "Solo practice"
				if p.Turns.Score > 0 {
					r.pay(p, 75, 50)
					p.Last += " • +75 G"
				}
			}
			continue
		}
		r.resolveSpecial(d)
		x, y := a.Turns, b.Turns
		w := sideFor(x.Score - y.Score)
		if a.Retreat != b.Retreat {
			w = 0
			if a.Retreat {
				w = 1
			}
		} else if x.DoneCount == 0 && y.DoneCount == 0 {
			a.Last = "No result"
			b.Last = "No result"
			continue
		} else if x.DoneCount == 0 {
			w = 1
		} else if y.DoneCount == 0 {
			w = 0
		}
		special := d.Game == 10 || d.Game == 15 || d.Game == 16
		for side, p := range []*Player{a, b} {
			label := "Draw"
			gold, xp := 50, 40
			if w == side {
				label = "Win"
				gold = 150
				xp = 100
			} else if w >= 0 {
				label = "Loss"
				gold = 0
				xp = 30
			}
			if special {
				gold = d.Money[side]
			}
			if p.Role() == 1 && p.Hero == 1 && w >= 0 && !special {
				if w == side {
					gold += 25
				} else {
					gold -= 15
				}
			}
			if w == side {
				o := r.enemy(p)
				if !p.Bot && !o.Bot {
					extra := bounty(o.Streak)
					if r.Side(p).Dragon[4] {
						extra = extra * 115 / 100
					}
					gold += extra
					p.Streak++
					p.Losses = 0
				}
				if p.Revenge {
					gold += 100
				}
				if p.Rally >= 0 {
					gold += 25
				}
				if o.Help < 0 && r.assisted(o) && !r.assisted(p) {
					gold += 150
				}
				p.Wins++
			}
			before := p.Gold
			r.pay(p, gold, xp)
			p.Last = fmt.Sprintf("%s • %s %d–%d • %+d G", games.Names[d.Game], label, p.Turns.Score, r.enemy(p).Turns.Score, p.Gold-before)
			p.Revenge = false
			p.Retry = false
		}
		if w < 0 {
			a.Rally = -1
			b.Rally = -1
			continue
		}
		p, o := r.P[d.Seats[w]], r.P[d.Seats[1-w]]
		if !p.Bot && !o.Bot {
			o.Streak = 0
			o.Losses++
		}
		if p.Role() == o.Role() {
			p.HeadToHead++
			o.HeadToHead--
			o.Deficit = max(o.Deficit, -o.HeadToHead)
			if p.HeadToHead > 0 {
				p.Comeback = max(p.Comeback, p.Deficit)
			}
		}
		o.Played = map[int]bool{}
		bonus := p.Boost
		if p.owns(7) && p.Turns.Score > 0 {
			bonus += 5
		}
		if p.Combo && p.owns(13) {
			bonus += 10
			p.Combo = false
			p.ItemRun = 0
		}
		if p.owns(19) {
			p.Crown[d.Game] = true
			bonus += min(15, len(p.Crown)*3)
		}
		if p.Role() == 2 {
			bonus += min(25, len(p.Played)*5)
			p.Played[d.Game] = true
			if p.Ult > 0 {
				bonus += 50
			}
		}
		if p.Role() == 3 {
			bonus += min(40, p.Run*5)
		}
		if p.Role() == 1 && p.Forced >= 0 {
			o.Hostile = 31
			o.HostileStart = r.Now
			o.HostileEnd = r.Now + 15000
			o.Immune = o.HostileEnd + 10000
		}
		if p.Level() >= 3 && p.Specialty == 2 {
			r.shield(w, p.Lane(), 30, 60000)
		}
		helper := r.P[ally(p.Slot, 1)]
		if r.assisted(p) && !r.assisted(o) {
			bonus += 25
		}
		helpers := map[int]bool{}
		if role == 4 && r.Partner.Enabled {
			helpers[helper.Slot] = true
		}
		if r.assisted(p) {
			helpers[helper.Slot] = true
			if helper.Hero == 2 {
				helper.Cool["Gank"] -= 15000
			}
		}
		if p.Assist >= 0 {
			helpers[p.Assist] = true
		}
		if p.Rally >= 0 {
			helpers[p.Rally] = true
		}
		for idx := range helpers {
			q := r.P[idx]
			r.pay(q, 75, 50)
			q.Assists++
		}
		p.Rally = -1
		o.Rally = -1
		doubled := p.Role() == 3 && p.Ult > 0
		if !doubled && p.Double && p.owns(25) {
			doubled = true
			p.Double = false
		}
		hits = append(hits, Hit{p.Slot, o.Slot, p.Lane(), Base[p.Role()], bonus, doubled, o.Retreat})
	}
	r.damage(hits)
}

func (r *Room) assisted(p *Player) bool { return r.P[ally(p.Slot, 1)].Help == p.Role() }
