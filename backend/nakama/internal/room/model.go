package room

import (
	"legenz/internal/games"
	"math/rand"
)

const Seats = 10

var Roles = [5]string{"Guardian", "Strategist", "Scholar", "Duelist", "Tactician"}
var Champions = [5][3]string{{"Atlas", "Mnemos", "Bastion"}, {"Cipher", "Gambit", "Wraith"}, {"Athena", "Chronos", "Merlin"}, {"Volt", "Nova", "Echo"}, {"Luna", "Nexus", "Loki"}}
var Base = [5]int{300, 150, 300, 150, 150}
var Lane = [5]int{0, 1, 1, 2, 2}
var Lanes = [3]string{"Top", "Middle", "Bottom"}
var Teams = [2]string{"Blue", "Red"}

func Opp(i int) int        { return (i + 5) % 10 }
func team(i int) int       { return i / 5 }
func ally(i, role int) int { return i/5*5 + role }

type Config struct {
	Mode, Code, Owner string
	Short, Quick      bool
	Seed              int64
}

type Room struct {
	Partner PartnerBoard
	Config
	P                                            [Seats]*Player
	S                                            [2]Side
	Phase, Event, Notice                         string
	Now, LastWall, Start, End, Minute, CombatEnd int64
	Paused, Done, Final                          bool
	Winner                                       int
	Host                                         string
	R                                            *rand.Rand
	Previous, Repeat, Next                       [5]int
	Dragons                                      []int
	Rounds                                       [5]int
	Opening                                      [5]int
	Banned                                       map[int]bool
	Pair                                         [5]Duel
	EventData                                    EventState
	Pings                                        [2][]int64
	PingText                                     [2]string
	PingEnd                                      [2]int64
	Serial                                       int
}

type Side struct {
	HP                     [4]int
	Shield, Fortify, Floor [3]int64
	Guard                  [3]int
	Soul                   int
	Dragon                 [6]bool
	DragonCount            int
	Oracle, Titan          int64
	Barrier                bool
}

type Player struct {
	// Seat, draft and connection state.
	ID, Name                                 string
	Bot, Connected, Expired, Ready           bool
	Offline                                  int64
	Slot, Swap, Ban, Favorite                int
	Hero, Specialty, Difficulty, Route, Help int
	Skills                                   [2]int
	Seen                                     map[string]bool
	Requests                                 []string

	// Match-local stats.
	Gold, XP, Wins, Assists               int
	Attempts, Right, FarmGold, Defense    int
	TeamRight, Streak, Losses             int
	Decoys, Comeback, Deficit, HeadToHead int
	Times                                 []int64
	Played, Crown                         map[int]bool

	// Equipment, powers and their timers.
	Items                                     []int
	Supply                                    int
	Undo                                      *Purchase
	Cool                                      map[string]int64
	Immune, Protection, Hidden, Collective    int64
	HostileStart, HostileEnd                  int64
	Hostile, Link, Rally, Assist, Forced, Ult int
	Revenge, RevengeSpent, Second, Feather    bool
	Overdrive, Retreat, Double, Combo         bool
	Retry, Scout                              bool
	Run, ItemRun, Boost, Eligible             int
	OverHits, Extra, TeamVote                 int

	// Private feedback and active challenge.
	Note, Last, Feedback, Preview, Bonus string
	NoteUntil, PreviewUntil              int64
	Turns                                Run
	Saved                                *Run
}

type Run struct {
	Game, Step, Score, Tries, DoneCount, Target, Strikes          int
	Tasks                                                         []games.Task
	ID                                                            string
	Since, Deadline, Limit, StudyUntil, LockedAt, Sleep, StealEnd int64
	Move                                                          games.Move
	Locked, Finished, Stolen, Retried, IsFarm, Correct            bool
	Hidden                                                        []int
	Hint, Advice, History                                         string
	Added                                                         int64
}

type Duel struct {
	BonusStarted                             bool
	Seats                                    [2]int
	Game, Turn, Holder, Stones, High, Bidder int
	Start, Fuse, FlipAt                      int64
	Bid, Bet, Money, Messages                [2]int
	Board, Deck                              []int
	Removed                                  map[int]bool
	Shown                                    map[int]string
	Fake                                     [2]string
	Solo, Resolved                           bool
}

type Command struct {
	ID, Action, Question, Text string
	Picks                      []int
	Value, Target              int
}

func New(c Config, wall int64) *Room {
	r := &Room{Config: c, LastWall: wall, Phase: "Lobby", Host: c.Owner, Winner: -1, R: rand.New(rand.NewSource(c.Seed)), Banned: map[int]bool{}}
	for i := range r.S {
		r.S[i].HP = [4]int{3000, 3000, 3000, 5000}
		if c.Short {
			r.S[i].HP = [4]int{1500, 1500, 1500, 2500}
		}
	}
	return r
}

func (p *Player) Level() int { return min(10, 1+p.XP/150) }
func (p *Player) Role() int  { return p.Slot % 5 }
func (p *Player) Team() int  { return team(p.Slot) }
func (p *Player) Lane() int {
	if p.Role() == 1 {
		return p.Route
	}
	return Lane[p.Role()]
}

func (p *Player) Current() *games.Task {
	q := &p.Turns
	if q.Finished || q.Step >= len(q.Tasks) {
		return nil
	}
	return &q.Tasks[q.Step]
}

func (r *Room) notify(p *Player, n string) { p.Note = n; p.NoteUntil = r.Now + 3500 }
func (r *Room) Elapsed() int64 {
	if r.Start <= 0 {
		return 0
	}
	return r.Now - r.Start
}

func (r *Room) Side(p *Player) *Side { return &r.S[p.Team()] }
func (r *Room) enemy(p *Player) *Player {
	if r.Phase == "Duel" {
		for _, d := range r.Pair {
			if d.Seats[p.Team()] == p.Slot {
				return r.P[d.Seats[1-p.Team()]]
			}
		}
	}
	return r.P[Opp(p.Slot)]
}

func (p *Player) Spoiled(id int, now int64) bool {
	return p.Hostile == id && p.HostileStart <= now && now < p.HostileEnd
}

func (p *Player) Busy() bool { return p.Turns.Locked || p.Current() == nil }
func (r *Room) Brief() bool  { return r.Quick || r.Mode == "Practice" }
func (r *Room) MaxTower() int {
	if r.Short {
		return 1500
	}
	return 3000
}

func (r *Room) TeamPlayers(t int) []*Player { return r.P[t*5 : t*5+5] }
