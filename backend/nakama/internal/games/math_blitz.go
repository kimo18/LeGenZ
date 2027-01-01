package games

import (
	"fmt"
	"math/rand"
)

func mathBlitz(r *rand.Rand) Task {
	a, b := r.Intn(30)+2, r.Intn(19)+2
	t := numChoice(r, 20, fmt.Sprintf("%d + %d", a, b), a+b)
	t.Instant = true
	return t
}
