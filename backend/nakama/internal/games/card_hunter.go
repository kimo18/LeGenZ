package games

import "math/rand"

func Cards(removed map[int]bool, shown map[int]string) Task {
	a := labels(12)
	var valid []int
	for i := range a {
		if removed[i] {
			a[i] = ""
		} else if s := shown[i]; s != "" {
			a[i] = s
		} else {
			valid = append(valid, i)
		}
	}
	t := Task{Seconds: 4, Secret: true, Card: Card{Kind: "choice", Count: 1, Options: a, Prompt: "Turn over two matching relics.", Columns: 4, Instant: true}}
	t.Check = func(m Move) (Result, bool) {
		return Result{}, len(m.Picks) == 1 && !removed[m.Picks[0]] && shown[m.Picks[0]] == ""
	}
	t.Bot = func(r *rand.Rand, good bool) Move {
		if len(valid) == 0 {
			return Move{}
		}
		return Move{Picks: []int{valid[r.Intn(len(valid))]}}
	}
	return t
}
