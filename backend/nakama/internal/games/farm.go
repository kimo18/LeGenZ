package games

import (
	"fmt"
	"math/rand"
)

func Farm(r *rand.Rand, level int) Task {
	a, b := r.Intn(15)+2, r.Intn(8)+2
	switch level {
	case 0:
		return numChoice(r, 5, fmt.Sprintf("%d + %d", a, b), a+b)
	case 2:
		c := r.Intn(20) + 4
		return numChoice(r, 5, fmt.Sprintf("%d × %d + %d", a+7, b, c), (a+7)*b+c)
	default:
		return numChoice(r, 5, fmt.Sprintf("%d × %d", a, b), a*b)
	}
}
