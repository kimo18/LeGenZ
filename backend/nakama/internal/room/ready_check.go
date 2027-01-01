package room

func (r *Room) ready(p *Player) bool {
	if r.Phase != "Accept" {
		return false
	}
	p.Ready = true
	for _, q := range r.P {
		if q == nil || !q.Ready {
			return true
		}
	}
	r.enter("Seats", 15)
	return true
}

func (r *Room) cancelCheck() {
	r.Phase = "Lobby"
	r.End = 0
	r.Notice = "Readiness check cancelled"
	for i, p := range r.P {
		if p == nil {
			continue
		}
		p.Ready = false
		if p.Bot {
			r.P[i] = nil
		}
	}
}

func (r *Room) expireCheck() {
	var missing []string
	for _, p := range r.P {
		if p != nil && !p.Ready && !p.Bot {
			missing = append(missing, p.ID)
		}
	}
	r.cancelCheck()
	for _, id := range missing {
		r.Leave(id)
	}
}
