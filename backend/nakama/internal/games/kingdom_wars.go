package games

func KingdomScore(a, b [3]int) int {
	points := 0
	for i, n := range a {
		if n > b[i] {
			points += 2
		} else if n == b[i] {
			points++
		}
	}
	return points
}
