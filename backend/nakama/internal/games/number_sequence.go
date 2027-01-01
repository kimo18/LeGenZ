package games

import (
	"fmt"
	"math/rand"
)

func pattern(r *rand.Rand) Task {
	n, d := r.Intn(35), r.Intn(11)+2
	return numChoice(r, 12, fmt.Sprintf("Constant step  •  %d, %d, %d, %d, ?", n, n+d, n+2*d, n+3*d), n+4*d)
}
