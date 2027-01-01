package room

func (r *Room) pay(p *Player, gold, xp int) {
	bonus := 0
	if r.Side(p).Titan > r.Now {
		bonus += 20
	}
	if p.owns(6) && p.Level() < 10 {
		xp = xp * (110 + focus(p)) / 100
	} else {
		xp = xp * (100 + focus(p)) / 100
	}
	p.XP += xp
	if gold > 0 {
		r.credit(p, gold, bonus)
	} else {
		p.Gold = max(0, p.Gold+gold)
	}
}

func focus(p *Player) int {
	if p.Level() >= 3 && p.Specialty == 0 {
		return 5
	}
	return 0
}

func (r *Room) credit(p *Player, gold, bonus int) int {
	extra := gold * bonus / 100
	if p.Link >= 0 && p.Link != p.Slot && p.owns(22) {
		share := extra / 5
		r.P[p.Link].Gold += share
		extra -= share
	}
	p.Gold += gold + extra
	return gold + extra
}

func (r *Room) farmPay(p *Player, d int) int {
	g, x := []int{10, 20, 35}[d], []int{5, 10, 20}[d]
	b := 0
	if !p.Spoiled(33, r.Now) {
		if p.owns(10) {
			b += 20
		} else if p.owns(1) {
			b += 8
		}
		if p.Specialty == 1 && p.Level() >= 3 {
			b += 5
		}
		if r.Side(p).Dragon[2] {
			b += 12
		}
		if r.Side(p).Titan > r.Now {
			b += 20
		}
	}
	if r.Minute >= 30 {
		b += 50
	}
	p.FarmGold += g
	r.pay(p, 0, x)
	return r.credit(p, g, b)
}

func bounty(n int) int {
	switch {
	case n >= 10:
		return 500
	case n >= 7:
		return 300
	case n >= 5:
		return 200
	case n >= 3:
		return 100
	}
	return 0
}
