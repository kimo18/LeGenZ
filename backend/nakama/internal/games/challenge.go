package games

import (
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

// Card is the only challenge data sent to a client. Private rules and solutions
// live in Task. A client submits indices in the order the player tapped them.
type Card struct {
	Drawing                        []int `json:"Drawing,omitempty"`
	Prompt, Kind, Art, Study, Hint string
	Options                        []string
	Count, Budget, Columns         int
	Instant                        bool
}

type Move struct {
	Picks []int
	Text  string
}

type Result struct {
	Points  int
	Correct bool
}

type Task struct {
	Card
	Seconds, StudyMS     int
	Key                  []int
	Answer, Reason, Clue string
	Check                func(Move) (Result, bool)
	Bot                  func(*rand.Rand, bool) Move
	Secret               bool
}

func (t Task) Grade(m Move) (Result, bool) {
	if len(m.Text) > 256 || len(m.Picks) > 128 {
		return Result{}, false
	}
	for _, i := range m.Picks {
		if i < 0 || i >= len(t.Options) {
			return Result{}, false
		}
	}
	if t.Check != nil {
		return t.Check(m)
	}
	if t.Kind == "text" {
		if strings.TrimSpace(m.Text) == "" {
			return Result{}, false
		}
		return yes(strings.EqualFold(t.Answer, strings.TrimSpace(m.Text))), true
	}
	if len(m.Picks) != max(1, t.Count) {
		return Result{}, false
	}
	if t.Count > 1 && t.Kind != "sequence" {
		used := map[int]bool{}
		for _, v := range m.Picks {
			if used[v] {
				return Result{}, false
			}
			used[v] = true
		}
	}
	if t.Kind == "multiple" {
		n := 0
		for _, v := range m.Picks {
			if slices.Contains(t.Key, v) {
				n++
			}
		}
		return Result{n, n == t.Count}, true
	}
	return yes(slices.Equal(m.Picks, t.Key)), true
}

func yes(ok bool) Result {
	if ok {
		return Result{1, true}
	}
	return Result{}
}

func (t Task) Auto(r *rand.Rand) Move {
	good := r.Intn(100) < 62
	if t.Bot != nil {
		return t.Bot(r, good)
	}
	if t.Kind == "text" || t.Kind == "number" {
		if good {
			return Move{Text: t.Answer}
		}
		return Move{Text: "0"}
	}
	if good && len(t.Key) > 0 {
		return Move{Picks: slices.Clone(t.Key)}
	}
	return Move{Picks: r.Perm(len(t.Options))[:max(1, t.Count)]}
}

func Choice(r *rand.Rand, seconds int, prompt string, items ...string) Task {
	a := slices.Clone(items)
	r.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
	return Task{Card: Card{Prompt: prompt, Kind: "choice", Options: a, Count: 1}, Seconds: seconds, Key: []int{slices.Index(a, items[0])}, Answer: items[0]}
}

func list(s string) []string { return strings.Split(s, "|") }
func number(n int) string    { return strconv.Itoa(n) }
func labels(n int) []string {
	a := make([]string, n)
	for i := range a {
		a[i] = number(i + 1)
	}
	return a
}

func numChoice(r *rand.Rand, sec int, q string, v int) Task {
	return Choice(r, sec, q, number(v), number(v+1+r.Intn(3)), number(v+4+r.Intn(5)), number(v-1-r.Intn(3)))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func View(t Task, study bool, hidden []int) Card {
	c := t.Card
	if study {
		c.Options = nil
		c.Kind = "study"
		c.Prompt = "Memorize this"
		return c
	}
	c.Study = ""
	if len(hidden) > 0 {
		c.Options = slices.Clone(c.Options)
		for _, i := range hidden {
			if i >= 0 && i < len(c.Options) {
				c.Options[i] = ""
			}
		}
	}
	return c
}
