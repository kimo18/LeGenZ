package games

import (
	"math/rand"
	"strings"
)

func wordScramble(r *rand.Rand) []Task {
	words := list("BRIDGE|PLANET|CASTLE|ORANGE|SILVER|FROZEN|ROCKET|WIZARD|SPRING|GARDEN|SHIELD|DRAGON|PENCIL|HELMET|BEACON|FLOWER")
	clues := list("Cross a river|Orbits a star|Stone fortress|Citrus fruit|Precious metal|Turned to ice|Space launcher|Spell caster|Season after winter|Grow plants here|Blocks a hit|Fire breather|Writing tool|Head protection|Guiding light|Plant in bloom")
	var out []Task
	for _, i := range r.Perm(len(words))[:2] {
		key := r.Perm(6)
		letters := make([]string, 6)
		for j, k := range key {
			letters[k] = string(words[i][j])
		}
		t := Task{Seconds: 12, Card: Card{Kind: "order", Count: 6, Columns: 6, Options: letters, Prompt: clues[i] + " • Build a six-letter word"}, Key: key, Answer: words[i]}
		t.Check = func(m Move) (Result, bool) {
			if len(m.Picks) != 6 {
				return Result{}, false
			}
			var b strings.Builder
			seen := [6]bool{}
			for _, x := range m.Picks {
				if seen[x] {
					return Result{}, false
				}
				seen[x] = true
				b.WriteString(letters[x])
			}
			return yes(b.String() == words[i]), true
		}
		out = append(out, t)
	}
	return out
}
