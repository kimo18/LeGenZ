package games

import "math/rand"

func defusal(r *rand.Rand) Task {
	a := list("Star|Moon|Sun|Gem")
	k := r.Perm(4)[:3]
	return Task{Seconds: 10, Secret: true, Card: Card{Kind: "sequence", Count: 3, Options: a, Prompt: "Partner's manual • " + a[k[0]] + " → " + a[k[1]] + " → " + a[k[2]]}, Key: k}
}
