package games

import (
	"math/rand"
	"slices"
)

func bluffMaster(r *rand.Rand) []Task {
	n := r.Intn(15) + 11
	v := n * n
	decoys := []string{number(v - 2), number(v + 10), number(v + 2), number(v - 10)}
	t := Task{Seconds: 10, Secret: true, Card: Card{Kind: "choice", Prompt: "Plant a wrong answer for " + number(n) + " squared.", Options: decoys, Count: 1}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	q := Choice(r, 20, "What is "+number(n)+" squared?", number(v), decoys[0], decoys[1], decoys[2])
	q.Secret = true
	return []Task{t, q}
}

func Plant(t *Task, fake string) {
	if !slices.Contains(t.Options, fake) {
		t.Options = slices.Clone(t.Options)
		t.Options[(t.Key[0]+1)%4] = fake
	}
}
