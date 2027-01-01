package games

import "strconv"

func Amounts(m Move, budget int) ([3]int, bool) {
	var a [3]int
	p := list(m.Text)
	if len(p) != 3 {
		return a, false
	}
	for i, s := range p {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 || v > budget {
			return a, false
		}
		a[i] = v
		budget -= v
	}
	return a, budget == 0
}

func Empire(budget int) Task             { return Allocate(budget, "Attack|Guard|Income", 15) }
func EmpireScore(a, b [3]int) (int, int) { return max(0, a[0]-b[1]), 10 + a[2]/2 }
