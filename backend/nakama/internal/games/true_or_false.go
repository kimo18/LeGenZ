package games

import "math/rand"

func truth(r *rand.Rand) Task {
	a, b := r.Intn(15)+2, r.Intn(10)+2
	v := a * b
	if r.Intn(2) == 0 {
		v += 1 + r.Intn(3)
	}
	t := Task{Seconds: 5, Card: Card{Kind: "choice", Count: 1, Options: list("True|False"), Instant: true, Prompt: number(a) + " × " + number(b) + " = " + number(v) + "   •   Pass the fuse!"}, Key: []int{0}, Secret: true}
	if v != a*b {
		t.Key[0] = 1
	}
	t.Answer = t.Options[t.Key[0]]
	return t
}
