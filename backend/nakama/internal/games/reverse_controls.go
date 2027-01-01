package games

import "math/rand"

func reverse(r *rand.Rand) Task {
	a := list("Left|Right|Up|Down")
	k := r.Intn(4)
	return Task{Seconds: 3, Card: Card{Kind: "choice", Options: a, Count: 1, Instant: true, Prompt: "Reversed controls • Move " + a[k^1]}, Key: []int{k}, Answer: a[k]}
}
