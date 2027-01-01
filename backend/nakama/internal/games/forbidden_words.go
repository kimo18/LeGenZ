package games

import (
	"math/rand"
	"slices"
)

func forbidden(r *rand.Rand) []Task {
	entries := []string{"Ocean|Sea|Wave|Water|Salty|Vast|Sail", "Castle|King|Fort|Tower|Stone|Moat|Knight", "Sun|Star|Sky|Light|Warm|Yellow|Dawn", "Piano|Keys|Music|Sound|Pedal|Black|Ivory", "Snow|Cold|White|Ice|Winter|Flake|Ski"}
	var out []Task
	for _, i := range r.Perm(len(entries))[:3] {
		a := list(entries[i])
		opts := a[1:]
		r.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		bad := list(entries[i])[1:4]
		t := Task{Seconds: 10, Secret: true, Card: Card{Kind: "choice", Prompt: "Clue for " + a[0] + " • Avoid " + bad[0] + ", " + bad[1] + ", " + bad[2], Options: opts, Count: 1}}
		t.Check = func(m Move) (Result, bool) {
			if len(m.Picks) != 1 {
				return Result{}, false
			}
			return yes(!slices.Contains(bad, opts[m.Picks[0]])), true
		}
		out = append(out, t)
	}
	return out
}
