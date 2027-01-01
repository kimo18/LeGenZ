package games

import (
	"math/rand"
	"strings"
)

func sequence(r *rand.Rand, n int) Task {
	k := []int{}
	a := []string{}
	for range n {
		v := r.Intn(4)
		k = append(k, v)
		a = append(a, number(v+1))
	}
	t := Task{Seconds: 10, StudyMS: n * 650, Card: Card{Kind: "sequence", Count: n, Options: labels(4), Prompt: "Repeat the flashes in order.", Study: "flash " + strings.Join(a, " ")}, Key: k, Answer: strings.Join(a, " ")}
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) != n {
			return Result{}, false
		}
		for i, v := range m.Picks {
			if k[i] != v {
				return Result{i, false}, true
			}
		}
		return Result{n, true}, true
	}
	t.Bot = func(r *rand.Rand, good bool) Move {
		p := append([]int{}, k...)
		if !good {
			p[r.Intn(n)] = r.Intn(4)
		}
		return Move{Picks: p}
	}
	return t
}
