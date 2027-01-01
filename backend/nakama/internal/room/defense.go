package room

func (r *Room) weakest(t int) int {
	idx := -1
	for i, h := range r.S[t].HP[:3] {
		if h > 0 && (idx < 0 || h < r.S[t].HP[idx]) {
			idx = i
		}
	}
	return idx
}

func (r *Room) shield(t, lane, n int, d int64) bool {
	s := &r.S[t]
	if s.HP[lane] == 0 {
		return false
	}
	if s.Shield[lane] <= r.Now {
		s.Guard[lane] = 0
	}
	if s.Guard[lane] >= 450 {
		return false
	}
	s.Guard[lane] = min(450, s.Guard[lane]+n)
	s.Shield[lane] = r.Now + d
	return true
}

func (r *Room) repair(p *Player, lane, n int) bool {
	s := r.Side(p)
	hp := s.HP[lane]
	if r.Minute >= 30 || hp <= 0 || hp >= r.MaxTower() {
		return false
	}
	s.HP[lane] = min(r.MaxTower(), hp+n)
	p.Defense += s.HP[lane] - hp
	return true
}
