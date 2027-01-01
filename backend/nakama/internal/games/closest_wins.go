package games

import (
	"fmt"
	"math/rand"
	"strconv"
)

func closestWins(r *rand.Rand) Task {
	days := r.Intn(30) + 3
	value := days * 1440
	t := Task{Seconds: 20, Secret: true, Card: Card{Kind: "number", Prompt: fmt.Sprintf("How many minutes are in %d days? Closest wins.", days)}, Answer: number(value)}
	t.Check = func(m Move) (Result, bool) {
		n, e := strconv.Atoi(m.Text)
		if e != nil || n < 0 || n > 99999999 {
			return Result{}, false
		}
		return Result{100000000 - abs(n-value), n == value}, true
	}
	t.Bot = func(r *rand.Rand, good bool) Move {
		spread := 3000
		if good {
			spread = 60
		}
		return Move{Text: number(value + r.Intn(spread) - spread/2)}
	}
	return t
}
