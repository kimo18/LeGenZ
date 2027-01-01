package games

import (
	"math/rand"
	"strings"
)

func track(r *rand.Rand) Task {
	k := r.Perm(7)[:2]
	shift := r.Intn(6) + 1
	a := []string{number(k[0] + 1), number(k[1] + 1)}
	return Task{Seconds: 20, StudyMS: 15000, Card: Card{Kind: "multiple", Options: labels(7), Count: 2, Columns: 7, Prompt: "Choose the two sparks you tracked.", Study: "track " + strings.Join(a, " ") + " " + number(r.Intn(99999)) + " " + number(shift)}, Key: []int{(k[0] + shift) % 7, (k[1] + shift) % 7}}
}
