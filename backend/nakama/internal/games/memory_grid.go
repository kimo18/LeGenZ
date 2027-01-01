package games

import (
	"math/rand"
	"strings"
)

func memoryGrid(r *rand.Rand) Task {
	key := r.Perm(16)[:4]
	lit := make([]string, 4)
	for j, k := range key {
		lit[j] = number(k + 1)
	}
	return Task{Card: Card{Kind: "multiple", Prompt: "Select the four lit squares.", Options: labels(16), Study: "grid " + strings.Join(lit, " "), Columns: 4, Count: 4}, Key: key, Answer: strings.Join(lit, " · "), StudyMS: 4000, Seconds: 11}
}
