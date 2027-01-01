package games

import "math/rand"

func quick(r *rand.Rand) Task {
	t := Task{Seconds: 4, Secret: true, Card: Card{Kind: "choice", Options: []string{"Strike"}, Count: 1, Instant: true, Prompt: "Strike only when the diamond appears.", Art: "ring"}}
	if r.Intn(3) > 0 {
		t.StudyMS = 700 + r.Intn(2400)
	}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	return t
}
