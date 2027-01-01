package room

func (r *Room) activate(p, f, o *Player, lane, id int) bool {
	plan := r.Phase == "Plan" || r.Phase == "Farm"
	switch id {
	case 8, 35:
		return r.extend(p, 3000)
	case 9:
		if p.Busy() || p.Current().Secret || p.Current().Instant || r.Phase != "Duel" || p.Retry {
			return false
		}
		p.Retry = true
	case 12:
		if !plan {
			return false
		}
		r.preview(p, o.Role(), 1)
	case 16:
		return r.hide(p, 2)
	case 17:
		return r.extend(p, 4000)
	case 21:
		if !plan || r.nextEvent() != "" {
			return false
		}
		old := r.Next[p.Role()]
		for range 100 {
			v := r.draw(p.Role())
			if v != old {
				r.Next[p.Role()] = v
				return true
			}
		}
		return false
	case 22:
		if f == p {
			return false
		}
		p.Link = f.Slot
	case 24:
		if !plan {
			return false
		}
		r.preview(p, p.Role(), 3)
	case 26, 27, 28, 29, 30, 31, 32, 33:
		if o.Immune > r.Now || o.Hostile >= 0 {
			return false
		}
		if id == 29 && (o.Busy() || p.Busy() || o.Current().Secret || p.Current().Secret || o.Turns.Deadline-r.Now <= 5000) {
			return false
		}
		s := r.Side(o)
		if o.owns(11) && o.Cool["Barrier"] <= r.Now {
			o.Cool["Barrier"] = r.Now + 90000
			r.notify(o, "Mind Barrier blocked "+Items[id].Name)
			return true
		}
		if o.Protection > r.Now {
			o.Protection = 0
			r.notify(o, "Potion blocked "+Items[id].Name)
			return true
		}
		if s.Titan > r.Now && s.Barrier {
			s.Barrier = false
			r.notify(o, "Titan blocked sabotage")
			return true
		}
		duration := []int64{15, 15, 10, 1, 10, 8, 15, 30}[id-26]
		o.Hostile = id
		o.HostileStart = r.Now + 2000
		o.HostileEnd = o.HostileStart + duration*1000
		o.Immune = o.HostileEnd + 10000
		o.Extra = p.Slot
		r.notify(o, Items[id].Name+" incoming • Cleanse now")
	case 34:
		return r.hint(p)
	case 36:
		return r.cleanse(p)
	case 37:
		if !plan || p.Scout {
			return false
		}
		p.Scout = true
	case 38:
		p.Protection = r.Now + 60000
	case 39:
		return r.repair(p, lane, 100)
	default:
		return false
	}
	return true
}

func (r *Room) cleanse(p *Player) bool {
	if p.Hostile < 0 {
		return false
	}
	p.Hostile = -1
	p.Immune = r.Now + 10000
	return true
}

func (r *Room) hostileTick(p *Player) {
	if p.Hostile != 29 || r.Now < p.HostileStart || p.Extra < 0 {
		return
	}
	caster := r.P[p.Extra]
	p.Extra = -1
	if p.Busy() || caster.Busy() || p.Current().Secret || caster.Current().Secret {
		return
	}
	n := min(int64(2000), p.Turns.Deadline-r.Now-3000)
	before := caster.Turns.Deadline
	if n > 0 && r.extend(caster, n) {
		p.Turns.Deadline -= caster.Turns.Deadline - before
	}
}
