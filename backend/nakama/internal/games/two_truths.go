package games

import (
	"fmt"
	"math/rand"
)

// Mix arithmetic with geometry and time. Choose the false fact independently
// from the position of the answer so neither its wording nor operation is a tell.
func twoTruths(r *rand.Rand) []Task {
	out := make([]Task, 0, 2)
	for range 2 {
		a, b := 3+r.Intn(12), 2+r.Intn(8)
		shapes := []string{"triangle", "square", "pentagon", "hexagon", "heptagon", "octagon"}
		i := r.Intn(len(shapes))
		facts := []struct {
			statement string
			correct   int
		}{
			{fmt.Sprintf("%d × %d = %%d", a, b), a * b},
			{fmt.Sprintf("%d ÷ %d = %%d", a*b, a), b},
			{fmt.Sprintf("%d − %d = %%d", a+b, b), a},
			{fmt.Sprintf("%d + %d = %%d", a, b), a + b},
			{fmt.Sprintf("A %s has %%d sides", shapes[i]), 3 + i},
			{fmt.Sprintf("%d hours = %%d minutes", b), 60 * b},
			{fmt.Sprintf("%d weeks = %%d days", a), 7 * a},
			{fmt.Sprintf("%d cubes have %%d faces in total", b), b * 6},
		}
		order := r.Perm(len(facts))
		statements := make([]string, 3)
		offset := []int{-1, 1, 2}[r.Intn(3)]
		for pos, k := range order[:3] {
			f := facts[k]
			value := f.correct
			if pos == 0 {
				value += offset
			}
			statements[pos] = fmt.Sprintf(f.statement, value)
		}
		q := Choice(r, 12, "Find the one false statement.", statements...)
		f := facts[order[0]]
		q.Reason = fmt.Sprintf(f.statement, f.correct)
		out = append(out, q)
	}
	return out
}
