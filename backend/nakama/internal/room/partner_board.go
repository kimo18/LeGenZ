package room

import (
	"fmt"
	"legenz/internal/games"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

type PartnerBoard struct {
	Drawing       [2][]int
	Volunteers    [2]bool
	Enabled       bool
	Answered      [2]bool
	GuessCount    [2]int
	Call          [2]string
	Runner, Steps [2]int
}

func paired(id int) bool { return id == 42 || id == 43 || id == 44 || id == 47 || id == 48 }
func (r *Room) pairingAllowed() bool {
	if !paired(r.Next[4]) || r.nextEvent() != "" {
		return false
	}
	for _, idx := range []int{1, 4, 6, 9} {
		p := r.P[idx]
		if p.Bot || !p.Connected || p.Help >= 0 || p.Forced >= 0 {
			return false
		}
	}
	return true
}

func (r *Room) partnerCommand(p *Player, c Command) bool {
	if c.Action == "volunteer" {
		if (r.Phase != "Farm" && r.Phase != "Plan") || p.Role() != 1 || !r.pairingAllowed() {
			return false
		}
		r.Partner.Volunteers[p.Team()] = !r.Partner.Volunteers[p.Team()]
		return true
	}
	if r.Phase != "Duel" || !r.Partner.Enabled || p.Role() != 1 {
		return false
	}
	owner := r.P[ally(p.Slot, 4)]
	q := &owner.Turns
	side := p.Team()
	b := &r.Partner
	if owner.Current() == nil || q.ID != c.Question || r.Now >= q.Deadline || b.Answered[side] {
		return false
	}
	t := owner.Current()
	switch q.Game {
	case 48:
		if len(c.Picks) != 3 || b.Call[side] != "" {
			return false
		}
		a := []string{}
		for _, k := range c.Picks {
			if k < 0 || k >= 4 {
				return false
			}
			a = append(a, t.Options[k])
		}
		b.Call[side] = strings.Join(a, " → ")
		return true
	case 44:
		if len(c.Picks) != 1 || c.Picks[0] < 0 || c.Picks[0] > 3 || b.Call[side] == "" {
			return false
		}
		dir := c.Picks[0]
		old := b.Runner[side]
		v := old + []int{-5, 1, 5, -1}[dir]
		b.Call[side] = ""
		b.Steps[side]++
		q.DoneCount++
		if v >= 0 && v < 25 && t.Options[v] != "Wall" && (dir%2 == 0 || v/5 == old/5) {
			b.Runner[side] = v
		}
		q.Score = games.DistanceScore(t.Options, b.Runner[side], b.Steps[side])
		if b.Runner[side] == 24 {
			q.Locked = true
			b.Answered[side] = true
		}
		r.renew(q)
		return true
	}
	if !q.Locked || b.Call[side] == "" {
		return false
	}
	ask := r.partnerGuess(q.Game, t, b.Call[side], q.Step)
	v, ok := ask.Grade(games.Move{Picks: c.Picks})
	if !ok {
		return false
	}
	b.GuessCount[side]++
	if q.Game == 43 {
		if !v.Correct && b.GuessCount[side] < 3 {
			r.renew(q)
			return true
		}
		if v.Correct {
			v.Points = 4 - b.GuessCount[side]
		}
	}
	if q.Game == 42 && !q.Correct {
		v.Points = 0
	}
	q.Score += v.Points
	b.Answered[side] = true
	return true
}

func (r *Room) partnerGuess(id int, t *games.Task, call string, step int) games.Task {
	rng := rand.New(rand.NewSource(r.Seed + 100*r.Minute + int64(step)))
	switch id {
	case 42:
		word := strings.Split(strings.TrimPrefix(t.Prompt, "Clue for "), " •")[0]
		options := []string{word}
		for _, s := range []string{"Castle", "Ocean", "Sun", "Piano", "Snow"} {
			if s != word && len(options) < 4 {
				options = append(options, s)
			}
		}
		return games.Choice(rng, 10, "Your partner says “"+call+"”. Which word?", options...)
	case 43:
		word := t.Answer
		opts := []string{word}
		for _, s := range []string{"Tree", "House", "Snowman", "Sailboat"} {
			if word != s {
				opts = append(opts, s)
			}
		}
		return games.Choice(rng, 30, "Sketch from top to bottom • "+call, opts...)
	default:
		pair := strings.Split(strings.Split(strings.TrimPrefix(t.Prompt, "Help your partner connect "), ".")[0], " + ")
		distractors := []string{"Bread", "Bell", "Road", "River", "Wool", "Metal", "Rain", "Book", "Garden", "Shell", "Sky", "Pencil"}
		a := slices.Clone(pair)
		for _, j := range rng.Perm(len(distractors)) {
			if !slices.Contains(a, distractors[j]) {
				a = append(a, distractors[j])
			}
			if len(a) == 4 {
				break
			}
		}
		rng.Shuffle(4, func(i, j int) { a[i], a[j] = a[j], a[i] })
		return games.Task{Card: games.Card{Kind: "multiple", Count: 2, Prompt: "Pick two words linked by " + call, Options: a}, Key: []int{slices.Index(a, pair[0]), slices.Index(a, pair[1])}}
	}
}

func (r *Room) sendClue(p *Player, m games.Move, correct bool) bool {
	q := &p.Turns
	t := p.Current()
	b := &r.Partner
	side := p.Team()
	if !b.Enabled || p.Role() != 4 || !paired(q.Game) || q.Game == 48 {
		return false
	}
	if q.Game == 44 {
		if len(m.Picks) != 1 || m.Picks[0] < 0 || m.Picks[0] > 3 || b.Call[side] != "" {
			return true
		}
		b.Call[side] = []string{"North", "East", "South", "West"}[m.Picks[0]]
		r.renew(q)
		return true
	}
	var words []string
	for _, k := range m.Picks {
		words = append(words, t.Options[k])
	}
	b.Call[side] = strings.Join(words, " • ")
	q.Correct = correct
	q.Locked = true
	return true
}

func (r *Room) pairView(p *Player, v *Snapshot) {
	b := &r.Partner
	side := p.Team()
	if p.Role() == 1 && (r.Phase == "Farm" || r.Phase == "Plan") && r.pairingAllowed() {
		v.Offer = games.Names[r.Next[4]]
		v.Volunteer = b.Volunteers[side]
	}
	if !b.Enabled || r.Phase != "Duel" || p.Role() != 1 && p.Role() != 4 {
		return
	}
	owner := r.P[ally(p.Slot, 4)]
	q := &owner.Turns
	t := owner.Current()
	if t == nil || !paired(q.Game) {
		return
	}
	if p.Role() == 4 {
		if q.Game == 43 && r.Mode == "Private" {
			v.Card = &games.Card{Kind: "drawing", Prompt: "Draw a " + t.Answer + " without using letters."}
		} else if t.Kind == "path" {
			layout := ""
			for i, s := range t.Options {
				tile := "·"
				if s == "Wall" {
					tile = "■"
				}
				if i == 24 {
					tile = "G"
				}
				if i == b.Runner[side] {
					tile = "X"
				}
				layout += tile + "  "
				if i%5 == 4 {
					layout += "\n"
				}
			}
			v.Card = &games.Card{Kind: "choice", Count: 1, Options: []string{"North", "East", "South", "West"}, Prompt: "Guide X to G. Avoid ■.\n" + layout}
			v.Game = 0
			v.CanAct = b.Call[side] == "" && !q.Locked
		} else if q.Game == 48 {
			v.Card.Prompt = "Wait for your partner’s manual • " + b.Call[side]
			v.CanAct = b.Call[side] != "" && !q.Locked
		}
		return
	}
	v.Partner = true
	v.GameName = games.Names[q.Game] + " • Partner"
	v.Game = 0
	v.Step = q.Step + 1
	v.Total = len(q.Tasks)
	v.Time = q.Deadline - r.Now
	v.Question = q.ID
	v.Finished = false
	v.Locked = false
	v.CanAct = !b.Answered[side] && b.Call[side] != ""
	if q.Game == 48 {
		v.Card = &games.Card{Kind: "sequence", Count: 3, Options: t.Options, Prompt: "Send the manual • " + t.Prompt}
		v.CanAct = b.Call[side] == ""
	} else if q.Game == 44 {
		v.Card = &games.Card{Kind: "choice", Count: 1, Options: []string{"North", "East", "South", "West"}, Prompt: fmt.Sprintf("Runner on tile %d • %s", b.Runner[side]+1, b.Call[side])}
	} else if v.CanAct {
		card := r.partnerGuess(q.Game, t, b.Call[side], q.Step).Card
		if q.Game == 43 && len(b.Drawing[side]) > 0 {
			card.Prompt = "What did your partner draw?"
			card.Drawing = slices.Clone(b.Drawing[side])
		}
		v.Card = &card
	} else {
		v.Card = &games.Card{Kind: "wait", Prompt: "Waiting for a clue from " + owner.Name + " • Stage " + strconv.Itoa(q.Step+1)}
	}
}
