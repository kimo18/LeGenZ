package room

import (
	"fmt"
	"legenz/internal/games"
	"strings"
)

var Shared = []string{"Pulse", "Ward", "Aegis", "Focus", "Rally", "Purge", "Probe", "Recall"}
var SharedCD = []int{90, 120, 120, 90, 150, 150, 90, 120}
var Abilities = [5][3]string{
	{"Replay", "Fortify", "Unbreakable"}, {"Gank", "Scout", "Checkmate"}, {"Elimination", "Deep Thought", "Omniscience"}, {"Overdrive", "Second Chance", "Lightning Round"}, {"Lifeline", "Recovery", "Collective Intelligence"},
}

var AbilityCD = [5][3]int{{60, 90, 180}, {120, 60, 180}, {60, 75, 180}, {90, 75, 180}, {60, 90, 180}}

func (p *Player) Ability(n int) string {
	if n < 3 {
		return Abilities[p.Role()][n]
	}
	return Shared[p.Skills[n-3]]
}

func (r *Room) cast(p *Player, c Command) bool {
	v, target := c.Value, c.Target
	if target < 0 || target >= 5 {
		return false
	}
	lane := Lane[target]
	friend := r.P[ally(p.Slot, target)]
	rival := r.P[Opp(friend.Slot)]
	if c.Action == "item" {
		if v < 0 || v >= len(Items) || !p.owns(v) || v < 34 && p.Spoiled(31, r.Now) {
			return false
		}
		it := Items[v]
		if p.Cool[it.Name] > r.Now || !r.activate(p, friend, rival, lane, v) {
			return false
		}
		p.Cool[it.Name] = r.Now + int64(it.CD)*1000
		if v >= 34 {
			p.Supply = -1
		}
		p.Undo = nil
		return true
	}
	if v < 0 || v > 4 || p.Spoiled(28, r.Now) || v == 1 && p.Level() < 2 || v == 2 && p.Level() < 6 {
		return false
	}
	name := p.Ability(v)
	if p.Cool[name] > r.Now {
		return false
	}
	cd := 0
	if v >= 3 {
		cd = SharedCD[p.Skills[v-3]]
	} else {
		cd = AbilityCD[p.Role()][v]
	}
	s := r.Side(p)
	plan := r.Phase == "Farm" || r.Phase == "Plan" && r.End-r.Now > 3000
	switch name {
	case "Replay":
		if p.Busy() || p.Current().Study == "" || r.Now < p.Turns.StudyUntil {
			return false
		}
		p.Turns.StudyUntil = min(p.Turns.Deadline, r.Now+2000)
		if p.Hero == 1 {
			cd -= 10
		}
	case "Fortify":
		if s.HP[lane] <= 0 {
			return false
		}
		s.Fortify[lane] = r.Now + 15000
		if p.Hero == 0 {
			s.Fortify[lane] += 3000
		}
	case "Unbreakable":
		if s.HP[lane] <= 0 {
			return false
		}
		s.Floor[lane] = r.Now + 20000
	case "Gank":
		if !plan || target == 1 || r.nextEvent() != "" || p.Forced >= 0 || r.P[Opp(p.Slot)].Forced >= 0 || friend.Ult != 0 || rival.Ult != 0 || restricted(r.Next[target]) {
			return false
		}
		p.Help = target
		p.Route = lane
	case "Scout":
		if !plan {
			return false
		}
		r.preview(p, target, 1)
		if p.Hero == 0 {
			r.preview(p, target, 2)
		}
	case "Checkmate":
		other := r.P[Opp(p.Slot)]
		if !plan || target == 1 || other.Forced >= 0 || p.Help >= 0 || other.Help >= 0 || friend.Ult != 0 || rival.Ult != 0 || r.nextEvent() != "" {
			return false
		}
		p.Forced = target
	case "Elimination":
		if !r.hide(p, 2) {
			return false
		}
		if p.Hero == 0 {
			cd -= 10
		}
	case "Deep Thought":
		if !r.extend(p, 5000) {
			return false
		}
		if p.Hero == 1 {
			cd -= 15
		}
	case "Omniscience", "Lightning Round":
		if !plan || r.nextEvent() != "" || r.Minute >= 29 || r.P[Opp(p.Slot)].Ult != 0 {
			return false
		}
		for _, idx := range []int{1, 6} {
			if r.P[idx].Forced == p.Role() || r.P[idx].Help == p.Role() {
				return false
			}
		}
		p.Ult = 31
		if p.Role() == 2 {
			p.Ult = 5 + target%4
		}
		if r.Banned[p.Ult] {
			p.Ult = 0
			return false
		}
	case "Overdrive":
		if r.Phase != "Duel" || p.Busy() {
			return false
		}
		p.Overdrive = true
	case "Second Chance":
		if r.Phase != "Duel" || p.Busy() {
			return false
		}
		p.Second = true
	case "Lifeline":
		if friend == p || !r.hint(friend) && !r.extend(friend, 1000) {
			return false
		}
		friend.Assist = p.Slot
		if p.Hero == 1 {
			r.shield(p.Team(), lane, 30, 30000)
		} else if p.Hero == 2 {
			friend.Hidden = r.Now + 15000
		}
	case "Recovery":
		n := 150
		if p.Hero == 0 {
			n = 180
		}
		if !r.repair(p, lane, n) {
			return false
		}
	case "Collective Intelligence":
		if r.Phase != "Duel" || friend.Busy() || friend.Current().Secret {
			return false
		}
		friend.Collective = r.Now + 15000
	case "Pulse":
		if !plan {
			return false
		}
		for _, q := range r.TeamPlayers(p.Team()) {
			r.preview(q, target, 1)
		}
	case "Ward":
		if !plan || p.Scout {
			return false
		}
		p.Scout = true
	case "Aegis":
		if !r.shield(p.Team(), lane, 75, 30000) {
			return false
		}
	case "Focus":
		if !r.extend(p, 2000) {
			return false
		}
	case "Rally":
		if p == friend || friend.Rally >= 0 || !plan {
			return false
		}
		friend.Rally = p.Slot
	case "Purge":
		if !r.cleanse(friend) {
			return false
		}
	case "Probe":
		p.Preview = fmt.Sprintf("%s • Bounty %d G • Protected %t", rival.Name, bounty(rival.Streak), rival.Protection > r.Now || rival.Immune > r.Now)
		p.PreviewUntil = r.Now + 5000
	case "Recall":
		if p.Busy() || p.Turns.ID != c.Question {
			return false
		}
		r.renew(&p.Turns)
		r.notify(p, "Tentative choice cleared")
	default:
		return false
	}
	cut := 0
	if v < 2 {
		for _, lvl := range []int{4, 5, 7, 8, 9, 10} {
			if p.Level() >= lvl {
				cut += 2
			}
		}
	}
	if p.owns(14) {
		cut += 15
	}
	if p.owns(4) {
		cut += 5
	}
	if s.Dragon[3] {
		cut += 10
	}
	p.Cool[name] = r.Now + int64(cd*(100-min(25, cut))*10)
	p.Undo = nil
	return true
}

func restricted(id int) bool {
	switch id {
	case 9, 10, 13, 14, 15, 16, 18, 20, 30, 35, 37, 42, 43, 44, 45, 47, 48, 51:
		return true
	}
	return false
}

func (r *Room) preview(p *Player, role, n int) {
	a := []string{}
	for j := 0; j < n; j++ {
		idx := (role + j) % 5
		id := r.Next[idx]
		s := games.Names[id]
		if p.Spoiled(30, r.Now) {
			s = games.Names[r.draw(idx)] + " ?"
		}
		if r.P[ally(Opp(p.Slot), idx)].Hidden > r.Now || p.Spoiled(26, r.Now) {
			s = "Hidden"
		}
		a = append(a, s)
	}
	p.Preview = strings.Join(a, " / ")
	p.PreviewUntil = r.Now + 15000
}

func (r *Room) hint(p *Player) bool {
	if p.Busy() || p.Current().Secret || p.Current().Instant || p.Current().Clue == "" || p.Turns.Hint != "" || r.Phase == "Event" || p.Turns.Game == 4 {
		return false
	}
	p.Turns.Hint = p.Current().Clue
	return true
}
