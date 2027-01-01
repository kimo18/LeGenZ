package games

import (
	"embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
)

//go:embed questions.json
var assets embed.FS

type Question struct {
	ID, Language, Status, Prompt, Explanation, Hint string
	Version, Game                                   int
	Choices                                         []string
}

var Bank []Question

func init() {
	raw, _ := assets.ReadFile("questions.json")
	if err := json.Unmarshal(raw, &Bank); err != nil {
		panic(err)
	}
	if err := Validate(Bank); err != nil {
		panic(err)
	}
}

func Validate(qs []Question) error {
	seen := map[string]bool{}
	for _, q := range qs {
		if q.Status != "approved" || q.Version < 1 || q.Language != "en" || len(q.Choices) != 4 || q.ID == "" || seen[q.ID] || q.Explanation == "" || q.Prompt == "" {
			return fmt.Errorf("bad question %s", q.ID)
		}
		seen[q.ID] = true
		choices := map[string]bool{}
		for _, s := range q.Choices {
			if strings.TrimSpace(s) == "" || choices[s] {
				return fmt.Errorf("bad option %s", q.ID)
			}
			choices[s] = true
		}
	}
	return nil
}

func Quiz(r *rand.Rand, game, count int) []Task {
	var out []Task
	for _, i := range r.Perm(len(Bank)) {
		q := Bank[i]
		if game != 0 && game != q.Game {
			continue
		}
		t := Choice(r, 8, q.Prompt, q.Choices...)
		t.Reason = q.Explanation
		t.Clue = q.Hint
		out = append(out, t)
		if len(out) == count {
			break
		}
	}
	return out
}
