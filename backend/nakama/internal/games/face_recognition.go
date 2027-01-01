package games

import (
	"math/rand"
	"strings"
)

func faces(r *rand.Rand) Task {
	names := list("Iris|Nico|Eli")
	ids := r.Perm(10)[:3]
	a := []string{}
	b := []string{}
	k := r.Perm(3)
	for i, v := range ids {
		a = append(a, number(v)+":"+names[i])
		b = append(b, number(ids[k[i]]))
	}
	t := Task{Seconds: 24, StudyMS: 6000, Card: Card{Kind: "order", Count: 3, Options: names, Prompt: "Choose the names from left to right.", Study: "faces " + strings.Join(a, "|"), Art: "faces " + strings.Join(b, "|")}, Key: k}
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) != 3 || m.Picks[0] == m.Picks[1] || m.Picks[0] == m.Picks[2] || m.Picks[1] == m.Picks[2] {
			return Result{}, false
		}
		n := 0
		for i, v := range m.Picks {
			if v == k[i] {
				n++
			}
		}
		return Result{n, n == 3}, true
	}
	return t
}
