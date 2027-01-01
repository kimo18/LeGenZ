package games

import (
	"math/rand"
	"slices"
)

func drawing(r *rand.Rand) Task {
	patterns := []string{"Sailboat|0|1", "Snowman|2|2", "House|0|3", "Tree|2|4"}
	p := list(patterns[r.Intn(4)])
	t := Task{Seconds: 30, Secret: true, Answer: p[0], Card: Card{Kind: "sequence", Count: 2, Prompt: "Sketch a " + p[0] + " for the bot. Choose the top then bottom shape.", Options: list("Triangle|Hull|Circle|Square|Trunk"), Art: "sketch"}}
	for _, v := range p[1:] {
		t.Key = append(t.Key, int(v[0]-'0'))
	}
	t.Check = func(m Move) (Result, bool) { return yes(slices.Equal(m.Picks, t.Key)), len(m.Picks) == 2 }
	return t
}
