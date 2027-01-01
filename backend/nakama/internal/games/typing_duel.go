package games

import (
	"math/rand"
	"strings"
)

func typing(r *rand.Rand) Task {
	s := strings.Join(layout(r, 10), " ")
	t := Task{Seconds: 25, Card: Card{Kind: "text", Prompt: "Copy this line exactly.\n" + s}, Answer: s}
	t.Check = func(m Move) (Result, bool) {
		p := 0
		for i, c := range []byte(m.Text) {
			if i < len(s) && s[i] == c {
				p++
			} else {
				p--
			}
		}
		return Result{max(0, p), m.Text == s}, len(m.Text) > 0
	}
	return t
}
