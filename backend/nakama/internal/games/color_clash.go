package games

import "math/rand"

func colorClash(r *rand.Rand) Task {
	a := list("Ruby|Jade|Gold|Blue")
	k := r.Intn(4)
	return Task{Seconds: 3, Card: Card{Kind: "choice", Options: a, Count: 1, Prompt: "Match the ink, not the word.", Art: "ink " + number(k) + " " + a[(k+1+r.Intn(3))%4], Instant: true}, Key: []int{k}, Answer: a[k]}
}
