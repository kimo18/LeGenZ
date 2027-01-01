package games

import "math/rand"

func odd(r *rand.Rand) Task {
	a := make([]string, 16)
	for i := range a {
		a[i] = "OXO"
	}
	k := r.Intn(16)
	a[k] = "OXX"
	return Task{Seconds: 5, Card: Card{Kind: "choice", Prompt: "Find the odd tile.", Count: 1, Columns: 4, Options: a, Instant: true}, Key: []int{k}, Answer: "Slot " + number(k+1)}
}
