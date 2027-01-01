package games

import "math/rand"

func risk(r *rand.Rand) []Task {
	q := Farm(r, 2)
	q.Seconds = 16
	q.Secret = true
	t := Task{Seconds: 8, Secret: true, Card: Card{Kind: "choice", Count: 1, Prompt: "Pick a stake for " + q.Prompt, Options: list("+50 / −0|+100 / −25|+200 / −75|+400 / −200")}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	return []Task{t, q}
}
