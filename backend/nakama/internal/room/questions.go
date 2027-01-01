package room

import (
	"fmt"
	"legenz/internal/games"
	"slices"
	"strconv"
	"strings"
)

func (r *Room) begin(p *Player, at int64) {
	q := &p.Turns
	if q.Step >= len(q.Tasks) || at >= q.Limit {
		q.Finished = true
		return
	}
	if q.IsFarm {
		q.Tasks[q.Step] = games.Farm(r.R, p.Difficulty)
		q.Target = p.Difficulty
	}
	t := p.Current()
	if r.Partner.Enabled && p.Role() == 4 && paired(q.Game) {
		b := &r.Partner
		b.Call[p.Team()] = ""
		b.Drawing[p.Team()] = nil
		b.Answered[p.Team()] = false
		b.GuessCount[p.Team()] = 0
	}
	r.Serial++
	q.ID = strconv.Itoa(r.Serial)
	q.Since = at
	q.Locked = false
	q.Correct = false
	q.Retried = false
	q.Hidden = nil
	q.Added = 0
	q.StealEnd = 0
	q.Move = games.Move{}
	q.Advice = ""
	q.Hint = ""
	q.Deadline = min(q.Limit, at+int64(t.Seconds)*1000)
	q.StudyUntil = at + int64(t.StudyMS)
	if q.Game == 35 {
		q.StudyUntil = at
	}
	if t.Study != "" && p.owns(5) {
		q.StudyUntil += 500
	}
	if !t.Secret && len(t.Options) == 4 && !t.Instant && !r.Final && r.Phase != "Event" {
		p.Eligible++
		if p.owns(3) && p.Eligible%4 == 0 {
			r.hide(p, 1)
		}
		if p.Spoiled(27, r.Now) {
			r.scramble(t)
		}
		if p.Spoiled(32, r.Now) && t.Kind == "choice" {
			t.Options = append(slices.Clone(t.Options), "None of these")
		}
	}
	if p.owns(0) {
		r.extend(p, 1000)
	}
	if r.Side(p).Dragon[5] {
		r.extend(p, 1000)
	}
	if q.Game == 15 || q.Game == 51 || q.Game == 14 || q.Game == 18 || q.Game == 45 {
		q.History = ""
	}
	q.Sleep = at + int64(800+r.R.Intn(2000))
	if t.Instant {
		q.Sleep = at + int64(400+r.R.Intn(800))
	}
	if q.Game == 31 {
		q.Sleep = at + int64(1150+r.R.Intn(1800))
	}
	if q.Game == 38 {
		q.Sleep = at + int64(500+r.R.Intn(900))
	}
}

func (r *Room) next(p *Player, at int64) {
	q := &p.Turns
	if t := p.Current(); t != nil && !q.Locked && q.Game != 35 {
		p.Feedback = "Time up"
		if t.Answer != "" && !t.Secret {
			p.Feedback += " • " + t.Answer
		}
	}
	q.Step++
	r.begin(p, at)
}

func (r *Room) scramble(t *games.Task) {
	if t.Kind != "choice" || t.Check != nil || len(t.Key) != 1 {
		return
	}
	t.Options = slices.Clone(t.Options)
	r.R.Shuffle(len(t.Options), func(i, j int) { t.Options[i], t.Options[j] = t.Options[j], t.Options[i] })
	t.Key = []int{slices.Index(t.Options, t.Answer)}
}

func (r *Room) hide(p *Player, n int) bool {
	t := p.Current()
	q := &p.Turns
	if t == nil || q.Locked || t.Kind != "choice" || len(t.Key) != 1 || t.Secret || t.Instant || len(t.Options)-len(q.Hidden) <= 2 || r.Phase == "Event" {
		return false
	}
	for _, k := range r.R.Perm(len(t.Options)) {
		if !slices.Contains(t.Key, k) && !slices.Contains(q.Hidden, k) {
			q.Hidden = append(q.Hidden, k)
			n--
			if n == 0 || len(t.Options)-len(q.Hidden) <= 2 {
				break
			}
		}
	}
	return true
}

func (r *Room) extend(p *Player, ms int64) bool {
	q := &p.Turns
	t := p.Current()
	if t == nil || q.Locked || t.Secret || t.Instant || q.IsFarm || r.Phase != "Duel" || q.Game == 4 {
		return false
	}
	gain := min(ms, 5000-q.Added, q.Limit-q.Deadline)
	if gain <= 0 {
		return false
	}
	q.Deadline += gain
	q.Added += gain
	return true
}

func (r *Room) bot(p *Player) {
	if p.Busy() || !p.Bot && (p.Connected || r.Mode == "Ranked" || r.Mode == "Tournament") {
		return
	}
	q := &p.Turns
	if r.Now < q.Sleep || r.Now < q.StudyUntil {
		return
	}
	q.Sleep = r.Now + 900
	if q.Game == 35 && (p.Current().StudyMS == 0 || r.Now-q.Since < int64(p.Current().StudyMS)+300) {
		return
	}
	if q.Game == 38 {
		for i, v := range p.Current().Options {
			if v == strconv.Itoa(q.Target+1) {
				r.submit(p, games.Move{Picks: []int{i}})
				return
			}
		}
	}
	if q.Game == 16 && q.Step == 0 {
		r.submit(p, games.Move{Picks: []int{r.R.Intn(2)}})
		return
	}
	r.submit(p, p.Current().Auto(r.R))
}

func (r *Room) submit(p *Player, m games.Move) bool {
	q := &p.Turns
	t := p.Current()
	if t == nil || q.Locked || r.Now < q.StudyUntil || r.Now >= q.Deadline || r.Now >= q.Limit || q.Game == 38 && r.Now < q.LockedAt {
		return false
	}
	if r.Phase == "Duel" && !r.allowed(p) {
		return false
	}
	for _, i := range m.Picks {
		if slices.Contains(q.Hidden, i) {
			return false
		}
	}
	if q.Game == 28 {
		return r.mazeStep(p, m)
	}
	if r.Partner.Enabled && p.Role() == 4 && q.Game == 44 {
		if len(m.Picks) != 1 || m.Picks[0] < 0 || m.Picks[0] > 3 || r.Partner.Call[p.Team()] != "" {
			return false
		}
		return r.sendClue(p, m, false)
	}
	if r.Partner.Enabled && q.Game == 48 && r.Partner.Call[p.Team()] == "" {
		return false
	}
	result, ok := t.Grade(m)
	if !ok {
		return false
	}
	if q.Game == 16 && q.Step == 0 && p.Gold < stakes[m.Picks[0]] {
		return false
	}
	q.Move = m
	q.LockedAt = r.Now
	q.Correct = result.Correct
	q.DoneCount++
	p.Undo = nil
	if r.Phase == "Event" {
		q.Locked = true
		r.eventAnswer(p, result)
		return true
	}
	if q.IsFarm {
		q.Locked = true
		p.Attempts++
		if result.Correct {
			p.Right++
			value := r.farmPay(p, q.Target)
			p.Feedback = fmt.Sprintf("Correct • +%d G", value)
		} else {
			p.Feedback = "Answer • " + t.Answer
		}
		return true
	}
	if r.sendClue(p, m, result.Correct) {
		return true
	}
	if p.Saved != nil {
		q.Locked = true
		return true
	}
	if r.special(p, &result) {
		return true
	}
	if !result.Correct && p.Retry && !q.Retried && !t.Secret && !t.Instant {
		p.Retry = false
		q.Retried = true
		r.notify(p, "Double Mind • Try once more")
		return true
	}
	q.Locked = true
	if q.Added > 0 {
		q.Deadline = max(r.Now, q.Deadline-q.Added)
	}
	q.Score += result.Points
	if result.Correct && p.Connected && q.Added == 0 && !t.Secret && !t.Instant && t.StudyMS == 0 {
		p.Times = append(p.Times, r.Now-q.Since)
	}
	r.record(p, result.Correct)
	if !result.Correct && !t.Secret && !t.Instant {
		rival := r.enemy(p)
		other := &rival.Turns
		if !rival.Busy() && other.Step == q.Step && !other.Stolen && r.Now >= other.StudyUntil {
			other.StealEnd = min(other.Deadline, r.Now+3000)
		}
	}
	if result.Correct && q.StealEnd > r.Now && !q.Stolen {
		r.pay(p, 25, 0)
		q.Stolen = true
		r.notify(p, "Steal • +25 G")
	}
	p.Feedback = "Choice sealed"
	if !t.Secret {
		p.Feedback = "Miss"
		if result.Correct {
			p.Feedback = "Correct"
		}
		if t.Reason != "" {
			p.Feedback += " • " + t.Reason
		} else if t.Answer != "" {
			p.Feedback += " • " + t.Answer
		}
	}
	if q.Game == 31 {
		q.Score = max(0, q.Score)
		r.next(p, r.Now)
	}
	return true
}

func (r *Room) record(p *Player, good bool) {
	p.Attempts++
	if good {
		p.Right++
		p.Run++
		p.ItemRun++
		if p.Role() == 0 && p.Run%3 == 0 {
			idx := r.weakest(p.Team())
			if idx >= 0 {
				r.shield(p.Team(), idx, 60, 60000)
			}
		}
		if p.Overdrive && p.OverHits < 5 {
			p.Boost += 4
			if p.Hero == 1 {
				p.Boost++
			}
			p.OverHits++
		}
		if p.owns(13) && p.ItemRun >= 3 {
			p.Combo = true
		}
		if p.owns(25) && p.ItemRun%5 == 0 {
			p.Double = true
		}
	} else {
		if !p.Second {
			p.Run = 0
		}
		if !p.Second || p.Hero != 2 {
			p.ItemRun = 0
		}
		p.Second = false
	}
}

func (r *Room) suggest(p *Player, c Command) bool {
	if r.Phase != "Duel" || c.Target < 0 || c.Target > 4 {
		return false
	}
	q := r.P[ally(p.Slot, c.Target)]
	if q == p || q.Busy() || q.Current().Secret || q.Turns.ID != c.Question || (p.Help != q.Role() && q.Collective <= r.Now) {
		return false
	}
	if r.Now < q.Turns.StudyUntil || slices.Contains(q.Turns.Hidden, c.Value) || c.Value < 0 || c.Value >= len(q.Current().Options) {
		return false
	}
	q.Turns.Advice = p.Name + " suggests " + strings.TrimSpace(q.Current().Options[c.Value])
	return true
}
