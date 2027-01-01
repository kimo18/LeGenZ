package games

import (
	"math/rand"
	"slices"
)

func Territory(board []int, side int) Task {
	cells := labels(25)
	var legal []int
	for i, v := range board {
		if v != 0 {
			cells[i] = []string{"", "Blue", "Red", "Rock"}[v]
			continue
		}
		for j, u := range board {
			if u == side+1 && abs(i%5-j%5)+abs(i/5-j/5) == 1 {
				legal = append(legal, i)
				break
			}
		}
	}
	if len(legal) == 0 {
		cells = append(cells, "Pass")
		legal = []int{25}
	}
	t := Task{Seconds: 5, Secret: true, Card: Card{Kind: "choice", Count: 1, Options: cells, Prompt: "Claim an empty cell next to your land. A shared pick becomes rock.", Columns: 5}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 && slices.Contains(legal, m.Picks[0]) }
	t.Bot = func(r *rand.Rand, good bool) Move { return Move{Picks: []int{legal[r.Intn(len(legal))]}} }
	return t
}
