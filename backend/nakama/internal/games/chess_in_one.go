package games

import (
	"math/rand"
	"strings"
)

func chess(r *rand.Rand) Task {
	a := make([]string, 64)
	for i := range a {
		a[i] = string(rune('a'+i%8)) + number(8-i/8)
	}
	flip := r.Intn(2) == 0
	mirror := func(i int) int {
		if flip {
			return i ^ 7
		}
		return i
	}
	a[mirror(7)] = "Black K"
	a[mirror(21)] = "White K"
	a[mirror(22)] = "Queen"
	k := mirror(14)
	return Task{Seconds: 30, Card: Card{Kind: "choice", Options: a, Columns: 8, Count: 1, Prompt: "Checkmate in one. Choose the white queen's destination."}, Key: []int{k}, Answer: strings.ToUpper(a[k]), Reason: "The white king protects the queen beside the corner."}
}
