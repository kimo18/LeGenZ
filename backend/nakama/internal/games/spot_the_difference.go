package games

import (
	"math/rand"
	"slices"
	"strings"
)

func spot(r *rand.Rand) Task {
	a := layout(r, 15)
	b := slices.Clone(a[:12])
	key := r.Perm(12)[:3]
	var sol []string
	for j, k := range key {
		b[k] = a[12+j]
		sol = append(sol, number(k+1))
	}
	return Task{Seconds: 25, Card: Card{Kind: "multiple", Prompt: "Compare with the original. Pin three changed slots.", Art: "compare " + strings.Join(a[:12], "|"), Count: 3, Options: b, Columns: 4}, Key: key, Answer: strings.Join(sol, ", ")}
}
