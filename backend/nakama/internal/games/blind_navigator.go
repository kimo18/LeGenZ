package games

func DistanceScore(board []string, pos, steps int) int {
	if pos == 24 {
		return 1000 - min(900, steps)
	}
	seen := [25]bool{}
	seen[pos] = true
	todo := []int{pos}
	for dist := 0; len(todo) > 0; dist++ {
		var more []int
		for _, k := range todo {
			if k == 24 {
				return 25 - dist
			}
			for _, j := range []int{k - 5, k + 5, k - 1, k + 1} {
				if j >= 0 && j < 25 && !seen[j] && board[j] != "Wall" && abs(j%5-k%5)+abs(j/5-k/5) == 1 {
					more = append(more, j)
					seen[j] = true
				}
			}
		}
		todo = more
	}
	return 0
}
