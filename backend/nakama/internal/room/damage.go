package room

import (
	"fmt"
	"strings"
)

type Hit struct {
	Attacker, Defender, Lane, Base, Bonus int
	Double, Half                          bool
}

type impact struct{ target, lane, amount, mirror int }

func (r *Room) impact(h Hit) impact {
	t := 1 - team(h.Attacker)
	s := &r.S[t]
	a := &r.S[1-t]
	lane := h.Lane
	if s.HP[lane] == 0 {
		lane = 3
	}
	bonus := h.Bonus
	if a.Dragon[0] {
		bonus += 10
	}
	if lane != 3 && a.Titan > r.Now {
		bonus += 30
	}
	if lane != 3 && r.P[h.Attacker].owns(23) && s.HP[lane] < r.MaxTower()/4 {
		bonus += 30
	}
	raw := int64(h.Base * (100 + bonus))
	if h.Double {
		raw *= 2
	}
	raw = min(raw, int64(h.Base*300))
	if h.Half {
		raw /= 2
	}
	if lane == 3 && r.Minute >= 30 {
		if r.Minute == 30 {
			raw = raw * 3 / 2
		} else {
			raw *= 2
		}
	}
	reduce, fort, water, mirror := 0, 0, 0, 0
	if h.Defender >= 0 {
		p := r.P[h.Defender]
		if p.owns(15) {
			reduce = 20
		} else if p.owns(2) {
			reduce = 8
		}
		if p.owns(20) {
			mirror = 35
		}
		p.Defense += int(raw) * reduce / 10000
	}
	if lane != 3 {
		if s.Fortify[lane] > r.Now {
			fort = 40
		}
		if s.Dragon[1] {
			water = 10
		}
	}
	amount := int(raw * int64(100-reduce) * int64(100-fort) * int64(100-water) / 100000000)
	return impact{t, lane, amount, mirror}
}

// Snapshot all targets before subtracting HP. Distribute shared shields and
// overkill by proportion, then apply reflected damage once to those same paths.
func (r *Room) damage(hits []Hit) {
	var in [2][4]int
	var refl [2][4]int
	var before [2][4]int
	var list []impact
	for _, h := range hits {
		x := r.impact(h)
		in[x.target][x.lane] += x.amount
		list = append(list, x)
	}
	for t := range r.S {
		s := &r.S[t]
		before[t] = s.HP
		total := 0
		for _, n := range in[t] {
			total += n
		}
		soul := min(total, s.Soul)
		s.Soul -= soul
		left, rest := soul, total
		for j, n := range in[t] {
			if n == 0 {
				continue
			}
			block := n * left / rest
			left -= block
			rest -= n
			if j < 3 && s.Shield[j] > r.Now {
				used := min(n-block, s.Guard[j])
				block += used
				s.Guard[j] -= used
			}
			floor := 0
			if j < 3 && s.Floor[j] > r.Now {
				floor = 1
			}
			s.HP[j] = max(floor, s.HP[j]-(n-block))
			r.P[t*5].Defense += block
		}
	}
	for k, x := range list {
		if x.amount <= 0 {
			continue
		}
		t, l := x.target, x.lane
		lost := before[t][l] - r.S[t].HP[l]
		path := hits[k].Lane
		if before[1-t][path] == 0 {
			path = 3
		}
		refl[1-t][path] += lost * x.amount * x.mirror / (100 * in[t][l])
		if l < 3 && r.S[t].Fortify[l] > r.Now && r.P[t*5].Hero == 2 {
			refl[1-t][path] += x.amount / 15
		}
	}
	var log []string
	for t := range r.S {
		s := &r.S[t]
		for j, n := range refl[t] {
			floor := 0
			if j < 3 && s.Floor[j] > r.Now {
				floor = 1
			}
			s.HP[j] = max(floor, s.HP[j]-n)
			if lost := before[t][j] - s.HP[j]; lost > 0 {
				label := []string{"top", "mid", "bot", "Core"}[j]
				log = append(log, fmt.Sprintf("%s %s −%d", Teams[t], label, lost))
				if j < 3 && s.HP[j] == 0 {
					for _, p := range r.TeamPlayers(1 - t) {
						r.pay(p, 200, 100)
					}
				}
			}
		}
	}
	r.Notice = strings.Join(log, "   •   ")
	if r.Notice == "" {
		r.Notice = "No building damage"
	}
}
