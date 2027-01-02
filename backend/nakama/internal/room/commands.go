package room

import (
	"legenz/internal/games"
	"strings"
)

func (r *Room) Apply(id string, c Command) bool {
	p := r.Find(id)
	if p == nil || !p.Connected || p.Expired || r.Done || c.ID == "" || len(c.ID) > 64 || p.Seen[c.ID] || len(c.Text) > 256 || len(c.Picks) > 128 {
		return false
	}
	p.Seen[c.ID] = true
	p.Requests = append(p.Requests, c.ID)
	if len(p.Requests) > 256 {
		delete(p.Seen, p.Requests[0])
		p.Requests = p.Requests[1:]
	}
	if c.Action == "pause" && r.Mode == "Practice" {
		r.Paused = !r.Paused
		return true
	}
	if r.Paused {
		return false
	}
	ok := r.command(p, c)
	if !ok {
		r.notify(p, "Unavailable now • Check the clock, target or cost")
	}
	return ok
}

func (r *Room) command(p *Player, c Command) bool {
	v := c.Value
	switch c.Action {
	case "sketch":
		return r.shareSketch(p, c)
	case "volunteer", "partner":
		return r.partnerCommand(p, c)
	case "accept":
		return r.ready(p)
	case "practice_game", "practice_reset", "practice_repeat", "practice_skip":
		return r.practice(p, c)
	case "start":
		return r.start(p)
	case "seat":
		return r.move(p, v)
	case "skip":
		if r.Mode != "Ranked" && p.ID == r.Host && r.Brief() && r.Start == 0 && r.Phase != "Lobby" {
			r.transition()
			return true
		}
	case "ban", "pick", "hero", "specialty", "skill":
		return r.draft(p, c)
	case "difficulty":
		if v >= 0 && v < 3 {
			p.Difficulty = v
			return true
		}
	case "answer":
		if p.Current() == nil || p.Turns.ID != c.Question {
			return false
		}
		return r.submit(p, games.Move{Picks: c.Picks, Text: c.Text})
	case "buy", "undo", "sell":
		return r.shop(p, c)
	case "power", "item":
		if r.Start > 0 && !r.Final {
			return r.cast(p, c)
		}
	case "route":
		if p.Role() == 1 && v >= 0 && v < 3 && r.Phase != "Lobby" && (r.Phase == "Farm" || r.Phase == "Plan" && r.End-r.Now > 3000) {
			p.Route = v
			return true
		}
	case "retreat":
		if r.Phase == "Plan" && r.End-r.Now <= 3000 && r.P[ally(Opp(p.Slot), 1)].Help == p.Role() {
			p.Retreat = true
			return true
		}
	case "revenge":
		if r.Phase == "Plan" && !p.RevengeSpent && p.Losses >= 3 {
			p.Revenge = true
			p.RevengeSpent = true
			return true
		}
	case "ping":
		return r.ping(p, v)
	case "vote":
		if r.Phase == "Event" && v >= 0 && v < 3 {
			p.TeamVote = v
			return true
		}
	case "share":
		if r.Phase == "Event" {
			return r.share(p, c)
		}
	case "suggest":
		return r.suggest(p, c)
	case "promise":
		if r.Phase == "Duel" && p.Turns.Game == 15 && v >= 0 && v < 2 && !p.Busy() {
			d := r.duel(p)
			if d.Messages[p.Team()] < 2 {
				d.Messages[p.Team()]++
				r.notify(r.enemy(p), p.Name+[]string{" proposes Split", " plans to Steal"}[v])
				return true
			}
		}
	}
	return false
}

func (r *Room) ping(p *Player, i int) bool {
	if r.Start == 0 || i < 0 || i >= 7 || p.Current() != nil && p.Current().Secret {
		return false
	}
	t := p.Team()
	a := r.Pings[t]
	for len(a) > 0 && r.Now-a[0] >= 10000 {
		a = a[1:]
	}
	if len(a) >= 3 {
		return false
	}
	r.Pings[t] = append(a, r.Now)
	r.PingText[t] = p.Name + " • " + strings.Split("Help top|Help middle|Help bottom|Defend|Coming|Back away|Watch here", "|")[i]
	r.PingEnd[t] = r.Now + 5000
	return true
}
