package games

import "math/rand"

func higher(r *rand.Rand) Task {
	a := r.Intn(19) + 2
	b := a*a + 1 + r.Intn(10)
	key := []string{"Lower", "Higher"}
	if r.Intn(2) == 1 {
		b = a*a - 1 - r.Intn(3)
		key[0], key[1] = key[1], key[0]
	}
	return Choice(r, 5, "Is "+number(a)+" squared higher or lower than "+number(b)+"?", key...)
}
