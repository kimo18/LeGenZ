package games

import "math/rand"

func countdown(r *rand.Rand) Task {
	a := []int{2, 3, 4, 6}
	r.Shuffle(4, func(i, j int) { a[i], a[j] = a[j], a[i] })
	t := Task{Seconds: 30, Secret: true, Card: Card{Kind: "calculation", Count: 9, Options: []string{number(a[0]), number(a[1]), number(a[2]), number(a[3]), "+", "−", "×", "÷"}, Prompt: "Combine two numbers three times. Get as close to 24 as possible."}}
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) != 9 {
			return Result{}, false
		}
		pool := append([]int{}, a...)
		for j := 0; j < 9; j += 3 {
			x, op, y := m.Picks[j], m.Picks[j+1], m.Picks[j+2]
			if x == y || max(x, y) >= len(pool) {
				return Result{}, false
			}
			v, b := pool[x], pool[y]
			switch op {
			case 4:
				v += b
			case 5:
				v -= b
			case 6:
				v *= b
			case 7:
				if b == 0 || v%b != 0 {
					return Result{}, false
				}
				v /= b
			default:
				return Result{}, false
			}
			pool[x] = v
			pool = append(pool[:y], pool[y+1:]...)
		}
		return Result{1000 - abs(pool[0]-24), pool[0] == 24}, true
	}
	t.Bot = func(r *rand.Rand, good bool) Move { return Move{Picks: []int{0, 4, 1, 0, 4, 1, 0, 4, 1}} }
	return t
}
