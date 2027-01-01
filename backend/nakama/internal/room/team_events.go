package room

import (
	"fmt"
	"legenz/internal/games"
	"math/rand"
	"slices"
	"strings"
)

type EventState struct {
	Game, Dragon int
	Total        [2]int
	Scores       [2][5]int
	Votes        [10]int
	Agent        [2]int
	Clues        [10]string
	Words        [2]string
	Hearts       [10]int
	Attack       [10]int
	Leader       [2]int
	Order        []string
	Phrase       string
}

var Dragons = []string{"Fire", "Water", "Earth", "Wind", "Lightning", "Arcane"}

func event(minute int64) string {
	switch minute {
	case 4, 9, 12, 16, 20, 24, 28:
		return "Dragon"
	case 8:
		return "Oracle"
	case 15:
		return "Titan"
	case 11, 21:
		return "Team"
	}
	return ""
}

func (r *Room) eventName() string { return event(r.Minute) }
func (r *Room) nextEvent() string { return event(r.Minute + 1) }
func vote(prompt string, sec int, options ...string) games.Task {
	t := games.Task{Seconds: sec, Secret: true, Card: games.Card{Prompt: prompt, Kind: "choice", Count: 1, Options: options}}
	t.Check = func(m games.Move) (games.Result, bool) { return games.Result{}, len(m.Picks) == 1 }
	return t
}

func (r *Room) startEvent() {
	r.enter("Event", 40)
	r.Event = r.eventName()
	if r.Final {
		r.Event = "Final quiz"
	}
	r.EventData = EventState{}
	e := &r.EventData
	for i := range e.Votes {
		e.Votes[i] = -1
		e.Hearts[i] = 2
		e.Attack[i] = -1
	}
	switch r.Event {
	case "Dragon":
		if len(r.Dragons) == 0 {
			r.Dragons = r.R.Perm(6)
		}
		e.Dragon = r.Dragons[0]
		r.Dragons = r.Dragons[1:]
	case "Oracle":
		e.Order = []string{"Sun", "Key", "Gem", "Star", "Moon"}
		r.R.Shuffle(5, func(i, j int) { e.Order[i], e.Order[j] = e.Order[j], e.Order[i] })
	case "Team":
		pool := r.legal(5)
		if len(pool) > 0 {
			e.Game = pool[r.R.Intn(len(pool))]
		}
		e.Agent = [2]int{r.R.Intn(5), r.R.Intn(5)}
		e.Phrase = []string{"Gold key at dawn", "Follow the silver river", "Light the tower tonight", "Carry three blue stars"}[r.R.Intn(4)]
		e.Words = [2]string{e.Phrase, e.Phrase}
	}
	r.Notice = r.Event
	if r.Event == "Dragon" {
		r.Notice = Dragons[e.Dragon] + " Dragon"
	}
	if e.Game > 0 {
		r.Notice = games.Names[e.Game]
	}
	seed := r.R.Int63()
	for _, p := range r.P {
		rng := rand.New(rand.NewSource(seed))
		tasks := games.Quiz(rng, 0, 5)
		switch r.Event {
		case "Oracle":
			tasks = r.oracle(p)
		case "Titan":
			tasks[1] = games.Set(rng, 24)[0]
			tasks[1].Seconds = 8
			tasks[1].StudyMS = 2500
			tasks[2] = games.Set(rng, 17)[0]
			tasks[2].Seconds = 8
			tasks[3] = games.Farm(rng, 1)
			tasks[3].Seconds = 8
			tasks[4] = games.Set(rng, 48)[0]
			tasks[4].Seconds = 8
		case "Team":
			tasks = r.teamTasks(p, tasks)
		}
		p.Turns = Run{Tasks: tasks, Limit: r.End, Game: e.Game}
		p.Feedback = ""
		r.begin(p, r.Now)
	}
}

func (r *Room) oracle(p *Player) []games.Task {
	e := &r.EventData
	i := p.Role()
	if i < 4 {
		e.Clues[p.Slot] = e.Order[i] + " before " + e.Order[i+1]
	} else {
		e.Clues[p.Slot] = e.Order[0] + " first"
	}
	t := games.Task{Seconds: 40, Secret: true, Card: games.Card{Kind: "order", Count: 5, Options: []string{"Sun", "Key", "Gem", "Star", "Moon"}, Prompt: "Share your clue • " + e.Clues[p.Slot] + ". Captain locks the order."}}
	for _, v := range e.Order {
		t.Key = append(t.Key, slices.Index(t.Options, v))
	}
	t.Check = func(m games.Move) (games.Result, bool) {
		if len(m.Picks) != 5 {
			return games.Result{}, false
		}
		used := [5]bool{}
		n := 0
		for j, k := range m.Picks {
			if used[k] {
				return games.Result{}, false
			}
			used[k] = true
			if k == t.Key[j] {
				n++
			}
		}
		return games.Result{Points: n, Correct: n == 5}, true
	}
	if p.Bot {
		e.Votes[p.Slot] = 1
	}
	return []games.Task{t}
}

func (r *Room) teamTasks(p *Player, tasks []games.Task) []games.Task {
	e := &r.EventData
	switch e.Game {
	case 46:
		word := "River"
		if p.Role() == e.Agent[p.Team()] {
			word = "Lake"
		}
		return []games.Task{vote("Your word is "+word+". Send one clue.", 15, "Flow", "Bank", "Still", "Deep", "Water"), vote("Who has the different word?", 25, Roles[:]...)}
	case 49:
		out := []games.Task{}
		for i := range 5 {
			t := games.Task{Seconds: 8, Secret: true, Card: games.Card{Kind: "text", Prompt: "Pass the phrase • " + Roles[i]}}
			t.Check = func(m games.Move) (games.Result, bool) { return games.Result{}, len(m.Text) > 0 && len(m.Text) <= 90 }
			out = append(out, t)
		}
		return out
	case 50:
		a := []string{"Time", "Flight", "Healing", "Strength"}
		return []games.Task{vote("Choose your favorite power privately.", 10, a...), vote("Predict the whole room's favorite power.", 15, a...)}
	case 52:
		a := []games.Task{vote("Choose your team's secret President.", 5, Roles[:]...)}
		for _, t := range tasks[:3] {
			t.Seconds = 10
			t.Secret = true
			a = append(a, t)
		}
		return a
	}
	return tasks
}

func (r *Room) share(p *Player, c Command) bool {
	e := &r.EventData
	if r.Event == "Oracle" {
		e.Votes[p.Slot] = 1
		return true
	}
	if e.Game == 52 && c.Value >= 0 && c.Value < 10 {
		e.Attack[p.Slot] = c.Value
		return true
	}
	return false
}

func (r *Room) captain(t int) int {
	for _, p := range r.TeamPlayers(t) {
		if !p.Bot && p.Connected {
			return p.Slot
		}
	}
	return t * 5
}

func (r *Room) eventAnswer(p *Player, result games.Result) {
	e := &r.EventData
	q := &p.Turns
	i := p.Slot
	t := p.Team()
	k := 0
	if len(q.Move.Picks) > 0 {
		k = q.Move.Picks[0]
	}
	if r.Event == "Oracle" {
		e.Clues[i] = e.Clues[i] + " • " + orderText(p.Current().Options, q.Move.Picks)
		e.Votes[i] = 1
		if i == r.captain(t) {
			e.Total[t] = result.Points
		}
		return
	}
	switch e.Game {
	case 46:
		if q.Step == 0 {
			e.Clues[i] = p.Current().Options[k]
		} else if p.Role() != e.Agent[t] && k == e.Agent[t] {
			e.Total[t]++
		}
	case 49:
		if p.Role() == q.Step {
			if !p.Bot {
				e.Words[t] = strings.TrimSpace(q.Move.Text)
			}
		}
	case 50:
		if q.Step == 0 {
			e.Votes[i] = k
		} else {
			e.Attack[i] = k
		}
	case 52:
		if q.Step == 0 {
			e.Votes[i] = k
		} else if result.Correct {
			if e.Attack[i] < 0 {
				e.Attack[i] = r.R.Intn(5)
			}
			e.Scores[t][q.Step]++
			p.TeamRight++
		}
	default:
		if result.Correct {
			p.TeamRight++
			q.Score++
			e.Total[t]++
			e.Scores[t][q.Step]++
		}
	}
}

func orderText(a []string, ids []int) string {
	var out []string
	for _, id := range ids {
		out = append(out, a[id])
	}
	return strings.Join(out, " → ")
}

func most(votes []int, fallback int) int {
	counts := [5]int{}
	for _, i := range votes {
		if i >= 0 && i < 5 {
			counts[i]++
		}
	}
	best := slices.Max(counts[:])
	if fallback >= 0 && fallback < 5 && counts[fallback] == best {
		return fallback
	}
	return slices.Index(counts[:], best)
}

func (r *Room) eventStep(p *Player) {
	q := &p.Turns
	e := &r.EventData
	if e.Game == 49 && p.Role() == q.Step && !q.Locked && !p.Bot {
		e.Words[p.Team()] = ""
	}
	if e.Game != 52 || p.Slot != 0 {
		return
	}
	if q.Step == 0 {
		for t := range 2 {
			e.Leader[t] = most(e.Votes[t*5:t*5+5], e.Votes[r.captain(t)])
		}
		return
	}
	var net [10]int
	for i, player := range r.P {
		if player.Turns.Correct {
			v := e.Attack[i]
			if v < 0 {
				continue
			}
			if v >= 5 {
				net[ally(i, v-5)]++
			} else {
				net[ally(Opp(i), v)]--
			}
		}
		e.Attack[i] = -1
	}
	for i, n := range net {
		e.Hearts[i] = max(0, e.Hearts[i]+min(0, n))
	}
}

func (r *Room) settleEvent() {
	e := &r.EventData
	if r.Event == "Titan" {
		e.Total = [2]int{}
		for i := range 5 {
			w := sideFor(e.Scores[0][i] - e.Scores[1][i])
			if w == -1 {
				e.Total[0]++
				e.Total[1]++
			} else {
				e.Total[w] += 2
			}
		}
	}
	switch e.Game {
	case 46:
		for t, n := range e.Total {
			if n < 3 {
				e.Total[t]++
			}
		}
	case 49:
		for t, s := range e.Words {
			a := strings.Fields(strings.ToLower(s))
			for i, v := range strings.Fields(strings.ToLower(e.Phrase)) {
				if i < len(a) && a[i] == v {
					e.Total[t]++
				}
			}
		}
	case 50:
		var counts [4]int
		for _, v := range e.Votes {
			if v >= 0 {
				counts[v]++
			}
		}
		m := slices.Max(counts[:])
		for i, v := range e.Attack {
			if v >= 0 && m > 0 && counts[v] == m {
				e.Total[team(i)]++
			}
		}
	case 52:
		for t := range 2 {
			e.Total[t] = e.Hearts[t*5+e.Leader[t]] * 11
			for _, v := range e.Hearts[t*5 : t*5+5] {
				e.Total[t] += v
			}
		}
	}
	w := sideFor(e.Total[0] - e.Total[1])
	for _, p := range r.P {
		p.Last = fmt.Sprintf("%s • Blue %d / Red %d", r.Notice, e.Total[0], e.Total[1])
	}
	if r.Final {
		r.finish(w)
		return
	}
	if w < 0 {
		r.Notice += " • Draw"
		return
	}
	s := &r.S[w]
	r.Notice += " • " + Teams[w] + " wins"
	for _, p := range r.TeamPlayers(w) {
		g, x := 200, 120
		if p.Role() == 1 {
			g = 240
		}
		if r.Event == "Team" {
			g = 250
			x = 150
		}
		r.pay(p, g, x)
	}
	switch r.Event {
	case "Dragon":
		s.Dragon[e.Dragon] = true
		s.DragonCount++
		if s.DragonCount == 3 {
			s.Soul = 450
		}
	case "Titan":
		s.Titan = r.Now + 180000
		s.Barrier = true
	case "Oracle":
		s.Oracle = r.Now + 180000
	case "Team":
		votes := []int{}
		for _, p := range r.TeamPlayers(w) {
			votes = append(votes, p.TeamVote)
		}
		lane := most(votes, r.P[r.captain(w)].TeamVote)
		r.damage([]Hit{{Attacker: w * 5, Defender: -1, Lane: lane, Base: 450}})
	}
}
