package games

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func TestQuestionSet(t *testing.T) {
	rng := rand.New(rand.NewSource(117))
	if err := Validate(Bank); err != nil {
		t.Fatal(err)
	}
	for game := 5; game <= 8; game++ {
		tasks := Quiz(rng, game, 3)
		if len(tasks) != 3 {
			t.Fatal("insufficient questions", game)
		}
		seen := map[string]bool{}
		for _, q := range tasks {
			if seen[q.Prompt] || q.Options[q.Key[0]] != q.Answer || q.Reason == "" {
				t.Fatal("invalid task", q.Prompt)
			}
			seen[q.Prompt] = true
		}
	}
}

func TestLieVaries(t *testing.T) {
	rng := rand.New(rand.NewSource(41))
	lieTypes := map[string]bool{}
	positions := map[int]bool{}
	for range 100 {
		for _, q := range twoTruths(rng) {
			if !slices.Contains(q.Options, q.Answer) || q.Answer == q.Reason || strings.Contains(q.Answer, "%!") {
				t.Fatal(q)
			}
			lieTypes[strings.Fields(q.Answer)[1]] = true
			positions[q.Key[0]] = true
		}
	}
	if len(lieTypes) < 6 || len(positions) != 3 {
		t.Fatal("predictable lie")
	}
}
