package games

import (
	"math/rand"
	"slices"
	"strings"
)

func timeline(r *rand.Rand) Task {
	events := list("Printing press in Europe|First powered airplane flight|First human in space|Moon landing|First space shuttle flight|World Wide Web proposed|First crew on the ISS|First image of a black hole")
	ids := r.Perm(len(events))[:3]
	slices.Sort(ids)
	a := []string{events[ids[0]], events[ids[1]], events[ids[2]]}
	t := Choice(r, 28, "Tap the three events from earliest to latest.", a...)
	t.Kind = "order"
	t.Count = 3
	t.Key = nil
	t.Answer = strings.Join(a, " → ")
	for _, s := range a {
		t.Key = append(t.Key, slices.Index(t.Options, s))
	}
	t.Check = func(m Move) (Result, bool) {
		p := m.Picks
		if len(p) != 3 || p[0] == p[1] || p[0] == p[2] || p[1] == p[2] {
			return Result{}, false
		}
		score := 0
		for i, x := range p {
			for _, y := range p[i+1:] {
				if slices.Index(t.Key, x) < slices.Index(t.Key, y) {
					score++
				}
			}
		}
		return Result{score, score == 3}, true
	}
	return t
}
