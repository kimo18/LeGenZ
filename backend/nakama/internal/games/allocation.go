package games

import "math/rand"

func Allocate(budget int, labels string, seconds int) Task {
	t := Task{Seconds: seconds, Secret: true, Card: Card{Kind: "allocation", Prompt: "Distribute all " + number(budget) + " points.", Options: list(labels), Budget: budget, Count: 3}}
	// Values are encoded in text to distinguish quantities from option indices.
	t.Check = func(m Move) (Result, bool) { _, ok := Amounts(m, budget); return Result{}, ok }
	t.Bot = func(r *rand.Rand, good bool) Move {
		a := r.Intn(budget + 1)
		b := r.Intn(budget - a + 1)
		return Move{Text: number(a) + "|" + number(b) + "|" + number(budget-a-b)}
	}
	return t
}
