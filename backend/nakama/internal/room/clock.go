package room

import "legenz/internal/games"

// Advance uses the server's receive timestamp. Step at most a tenth of a
// second so delayed ticks cannot skip a deadline or settle a round twice.
func (r *Room) Advance(wall int64) {
	if wall <= r.LastWall {
		return
	}
	delta := wall - r.LastWall
	r.LastWall = wall
	if r.Paused || r.Done {
		return
	}
	if r.Phase == "Lobby" {
		r.Now += delta
		return
	}
	for delta > 0 && !r.Done {
		dt := min(delta, int64(100))
		if r.End > r.Now {
			dt = min(dt, r.End-r.Now)
		}
		r.Now += dt
		delta -= dt
		for _, p := range r.P {
			if !p.Bot && !p.Connected && r.Now-p.Offline >= 90000 {
				p.Expired = true
			}
			r.hostileTick(p)
			if p.Hostile >= 0 && r.Now >= p.HostileEnd {
				p.Hostile = -1
			}
		}
		if r.Phase == "Duel" {
			r.stepDuels()
		}
		if r.Phase == "Farm" || r.Phase == "Event" {
			r.stepTasks()
		}
		if r.Now >= r.End {
			r.transition()
			if r.Phase == "Lobby" {
				r.Now += delta
				return
			}
		}
	}
}

func (r *Room) transition() {
	switch r.Phase {
	case "Accept":
		r.expireCheck()
	case "Seats":
		r.enter("Bans", 30)
	case "Bans":
		r.enter("Picks", 25)
	case "Picks":
		r.enter("Loadout", 50)
	case "Loadout":
		r.Start = r.Now
		r.Minute = 0
		r.Notice = "Opening farm • Eleven questions before the first duel"
		for _, p := range r.P {
			if p.Role() == 3 && p.Hero == 0 {
				p.Run = 1
			}
		}
		r.farm(11)
	case "Farm":
		r.clear()
		r.enter("Plan", 5)
	case "Plan":
		r.Minute++
		if r.Minute >= 32 {
			a, b := r.S[0].HP, r.S[1].HP
			diff := a[3] - b[3]
			if diff == 0 {
				diff = a[0] + a[1] + a[2] - b[0] - b[1] - b[2]
			}
			if diff != 0 {
				r.finish(sideFor(diff))
				return
			}
			r.Final = true
		}
		if r.Final || r.eventName() != "" {
			r.startEvent()
		} else {
			r.startDuels()
		}
	case "Duel", "Event":
		if r.Phase == "Duel" {
			r.settleDuels()
		} else {
			r.settleEvent()
		}
		if r.Done {
			return
		}
		r.clear()
		a, b := r.S[0].HP[3], r.S[1].HP[3]
		if a == 0 && b == 0 {
			r.Final = true
			r.startEvent()
			return
		}
		if a == 0 || b == 0 {
			r.finish(sideFor(a - b))
			return
		}
		r.farm(3)
	}
}

func sideFor(diff int) int {
	if diff > 0 {
		return 0
	}
	if diff < 0 {
		return 1
	}
	return -1
}

func (r *Room) clear() {
	for _, p := range r.P {
		p.Turns = Run{}
	}
}

func (r *Room) finish(w int) {
	r.Winner = w
	r.Done = true
	r.Phase = "Results"
	r.End = r.Now
	r.clear()
	r.Notice = "Draw"
	if w >= 0 {
		r.Notice = Teams[w] + " wins"
	}
}

func (r *Room) farm(n int) {
	r.enter("Farm", int64(n*5))
	r.Event = ""
	r.planNext()
	for _, p := range r.P {
		p.Turns = Run{Tasks: make([]games.Task, n), IsFarm: true, Limit: r.End}
		r.begin(p, r.Now)
	}
}

func (r *Room) stepTasks() {
	for _, p := range r.P {
		q := &p.Turns
		if p.Current() == nil {
			continue
		}
		if r.Now >= q.Deadline {
			if r.Phase == "Event" {
				r.eventStep(p)
			}
			r.next(p, q.Deadline)
		}
		r.bot(p)
	}
}
