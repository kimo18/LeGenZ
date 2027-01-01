package room

import (
	"fmt"
	"legenz/internal/games"
	"slices"
	"strings"
)

type PublicSeat struct {
	Ready                                                        bool
	Name                                                         string
	Connected, Bot                                               bool
	Hero, Wins, Assists, Right, Attempts, Bounty, Swap, Favorite int
}

type Status struct {
	Name  string
	Wait  int64
	Level int
}

type Suggestion struct {
	Name, ID string
	Role     int
	Card     games.Card
}

type Snapshot struct {
	// Room and time. Durations are milliseconds.
	Code, Mode, Phase, Event               string
	Host, Quick, Short, Paused, Final      bool
	Clock, Left, Time, Age, StudyLeft, Now int64
	Winner                                 int

	// Public board and scoreboard.
	Seats  [10]*PublicSeat
	HP     [2][4]int
	Shield [2][3]int
	Buffs  [2]string
	Awards []Award
	Banned []int

	// Personal loadout and economy.
	Slot, Hero, Specialty, Level int
	Skills                       [2]int
	Powers                       [5]Status
	Items, Costs                 []int
	Supply, Gold, XP             int
	Cool                         map[string]int64
	Undo                         bool
	Ban, Favorite, Difficulty    int
	Route, Help, Vote, Target    int
	Revenge, Retreat             bool

	// Only the current player may act on this challenge.
	Question, GameName               string
	Game, Step, Total, Score         int
	Opponent, EnemyScore             int
	Locked, CanAct, Finished, IsFarm bool
	Card                             *games.Card
	Partner, Volunteer               bool
	Offer                            string
	Suggest                          *Suggestion

	Notice, Last, Feedback, Note   string
	Preview, Ping, Warning, Advice string
	History, Hint                  string
}

func Catalog() any {
	return map[string]any{"Names": games.Names, "Roles": Roles, "Champions": Champions, "Items": Items, "Shared": Shared, "Abilities": Abilities}
}

func (r *Room) View(p *Player) Snapshot {
	q := &p.Turns
	t := p.Team()
	v := Snapshot{
		Slot: p.Slot, Code: r.Code, Mode: r.Mode, Phase: r.Phase, Event: r.Event,
		Host: p.ID == r.Host, Short: r.Short, Quick: r.Brief(), Paused: r.Paused,
		Now: r.Now, Clock: r.Elapsed(), Left: max(0, r.End-r.Now), Winner: r.Winner,
		Level: p.Level(), Gold: p.Gold, XP: p.XP, Hero: p.Hero,
		Specialty: p.Specialty, Skills: p.Skills, Route: p.Route, Vote: p.TeamVote,
		Difficulty: p.Difficulty, Supply: p.Supply, Items: p.Items,
		Undo: p.Undo != nil, Ban: p.Ban, Favorite: p.Favorite, Notice: r.Notice,
		Last: p.Last, Feedback: p.Feedback,
		Revenge: p.Losses >= 3 && !p.RevengeSpent, Help: p.Help,
		Opponent: Opp(p.Slot), Final: r.Final, Target: p.Slot,
	}
	if r.Done {
		v.Awards = r.Awards()
	}
	for i, s := range r.S {
		v.HP[i] = s.HP
		for j, until := range s.Shield {
			if until > r.Now {
				v.Shield[i][j] = s.Guard[j]
			}
		}
		a := []string{}
		for k, on := range s.Dragon {
			if on {
				a = append(a, Dragons[k])
			}
		}
		if s.Titan > r.Now {
			a = append(a, "Titan")
		}
		if s.Oracle > r.Now {
			a = append(a, "Oracle")
		}
		if s.Soul > 0 {
			a = append(a, "Soul")
		}
		v.Buffs[i] = strings.Join(a, " · ")
	}
	for i, pl := range r.P {
		if pl != nil {
			u := &PublicSeat{Ready: pl.Ready, Name: pl.Name, Bot: pl.Bot, Connected: pl.Connected, Hero: pl.Hero, Wins: pl.Wins, Assists: pl.Assists, Bounty: bounty(pl.Streak), Swap: -1}
			if team(i) == t {
				u.Swap = pl.Swap
				u.Favorite = pl.Favorite
			}
			if r.Done {
				u.Right = pl.Right
				u.Attempts = pl.Attempts
			}
			v.Seats[i] = u
		}
	}
	for i := range v.Powers {
		name := p.Ability(i)
		v.Powers[i] = Status{name, max(0, p.Cool[name]-r.Now), []int{1, 2, 6, 1, 1}[i]}
	}
	v.Cool = map[string]int64{}
	for k, n := range p.Cool {
		if n > r.Now {
			v.Cool[k] = n - r.Now
		}
	}
	if r.Phase == "Loadout" || r.Phase == "Farm" || r.Phase == "Plan" {
		for i := range Items {
			cost, _ := p.quote(i)
			v.Costs = append(v.Costs, cost)
		}
	}
	for i := range r.Banned {
		v.Banned = append(v.Banned, i)
	}
	slices.Sort(v.Banned)
	if p.NoteUntil > r.Now {
		v.Note = p.Note
	}
	if p.PreviewUntil > r.Now {
		v.Preview = p.Preview
	}
	if r.PingEnd[t] > r.Now {
		v.Ping = r.PingText[t]
	}
	if p.Hostile >= 0 {
		v.Warning = Items[p.Hostile].Name
		if r.Now < p.HostileStart {
			v.Warning += " incoming"
		}
	}
	if r.Phase == "Farm" || r.Phase == "Plan" {
		if r.Side(p).Oracle > r.Now {
			v.Preview = "Next • " + games.Names[r.Next[p.Role()]]
		}
		s := r.P[ally(Opp(p.Slot), 1)]
		if p.Scout {
			v.Warning = "Rival route • " + Lanes[s.Route]
		}
		if r.Phase == "Plan" && v.Left <= 3000 && s.Help >= 0 {
			v.Warning = "Rivals are helping " + Roles[s.Help]
			v.Retreat = s.Help == p.Role() && !p.Retreat
		}
		if r.nextEvent() != "" {
			v.Preview = "Next • " + r.nextEvent()
		}
	}
	if r.Phase != "Farm" && r.Phase != "Duel" && r.Phase != "Event" {
		return v
	}
	if r.Phase == "Duel" {
		for _, q := range r.TeamPlayers(t) {
			if q != p && q.Collective > r.Now && !q.Busy() && !q.Current().Secret && q.Turns.StudyUntil <= r.Now && len(q.Current().Options) > 0 {
				v.Suggest = &Suggestion{q.Name, q.Turns.ID, q.Role(), games.View(*q.Current(), false, q.Turns.Hidden)}
			}
		}
		if p.Help >= 0 {
			v.Target = ally(p.Slot, p.Help)
			q = &r.P[v.Target].Turns
		}
		other := r.enemy(r.P[v.Target])
		v.Opponent = other.Slot
		if q.Finished && other.Turns.Finished {
			v.EnemyScore = other.Turns.Score
		} else {
			v.EnemyScore = -1
		}
	}
	v.Game = q.Game
	v.GameName = games.Names[q.Game]
	v.IsFarm = q.IsFarm
	v.Advice = q.Advice
	v.Score = q.Score
	v.Hint = q.Hint
	v.History = q.History
	v.Finished = q.Finished
	v.Locked = q.Locked
	v.Step = q.Step + 1
	v.Total = len(q.Tasks)
	if q.IsFarm {
		v.GameName = []string{"Easy • 10 G", "Medium • 20 G", "Hard • 35 G"}[q.Target]
	}
	if p.Bonus != "" {
		v.GameName = p.Bonus
	}
	if r.Phase == "Event" {
		v.GameName = r.Notice
	}
	if q.Finished || q.Step >= len(q.Tasks) {
		r.pairView(p, &v)
		return v
	}
	task := q.Tasks[q.Step]
	v.Question = q.ID
	v.Age = r.Now - q.Since
	v.Time = max(0, q.Deadline-r.Now)
	v.StudyLeft = max(0, q.StudyUntil-r.Now)
	v.CanAct = !q.Locked && v.StudyLeft == 0 && v.Time > 0
	card := games.View(task, v.StudyLeft > 0, q.Hidden)
	if q.StealEnd > r.Now && !q.Locked {
		v.Advice = "Steal now • +25 G"
	}
	if r.Phase == "Duel" {
		d := r.duel(r.P[v.Target])
		if !r.allowed(r.P[v.Target]) {
			v.CanAct = false
			v.Advice = "Rival's turn"
			if d.Game != 30 {
				card.Options = nil
				card.Prompt = "Waiting for your rival"
			}
		}
		switch q.Game {
		case 4:
			for j, s := range strings.Split(task.Clue, "|") {
				if v.Age >= int64((j+1)*8000) {
					card.Prompt += " " + s
				}
			}
		case 10:
			v.Advice = fmt.Sprintf("High bid • %d", d.High)
		case 28:
			card.Budget = q.Target
		case 35:
			if task.StudyMS > 0 && v.Age >= int64(task.StudyMS) {
				card.Art = "diamond"
			}
		case 38:
			v.Advice = fmt.Sprintf("Next target • %d", q.Target+1)
		case 20, 30, 37:
			v.Advice = Teams[d.Holder] + " to play"
		}
	}
	if r.Phase == "Event" {
		e := r.EventData
		if r.Event == "Oracle" || e.Game == 46 && q.Step > 0 {
			clues := []string{}
			for _, pl := range r.TeamPlayers(t) {
				idx := pl.Slot
				if e.Clues[idx] != "" && (e.Game == 46 || e.Votes[idx] >= 0) {
					clues = append(clues, Roles[idx%5]+" • "+e.Clues[idx])
				}
			}
			v.History = strings.Join(clues, "\n")
			if r.Event == "Oracle" {
				v.Advice = "Captain • " + r.P[r.captain(t)].Name
			}
		}
		if e.Game == 49 {
			if p.Role() != q.Step {
				v.CanAct = false
				card.Kind = "wait"
				card.Prompt = Roles[q.Step] + " is passing the message"
			} else {
				card.Prompt = e.Words[t]
			}
		}
		if e.Game == 52 && q.Step > 0 {
			v.Advice = "Protect " + Roles[e.Leader[t]]
		}
	}
	v.Card = &card
	r.pairView(p, &v)
	return v
}
