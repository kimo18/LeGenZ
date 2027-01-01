package games

import "math/rand"

func targets(r *rand.Rand) Task {
	a := labels(5)
	r.Shuffle(5, func(i, j int) { a[i], a[j] = a[j], a[i] })
	t := Task{Seconds: 20, Card: Card{Kind: "choice", Prompt: "Tap 1 through 5 in order.", Options: a, Instant: true, Count: 1, Art: "targets"}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	return t
}
