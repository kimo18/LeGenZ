package games

import "math/rand"

func secretCode(r *rand.Rand) Task {
	key := r.Perm(6)[:3]
	t := Task{Seconds: 30, Secret: true, Key: key, Card: Card{Kind: "order", Options: labels(6), Count: 3, Prompt: "Find three different digits • Five guesses"}}
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) != 3 || m.Picks[0] == m.Picks[1] || m.Picks[0] == m.Picks[2] || m.Picks[1] == m.Picks[2] {
			return Result{}, false
		}
		a, _ := CodeHints(key, m.Picks)
		return yes(a == 3), true
	}
	return t
}

func CodeHints(key, guess []int) (int, int) {
	a, b := 0, 0
	for i, n := range guess {
		for j, m := range key {
			if n == m {
				if i == j {
					a++
				} else {
					b++
				}
			}
		}
	}
	return a, b
}
