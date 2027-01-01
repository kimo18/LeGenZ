package games

import (
	"math/rand"
	"slices"
)

func maze(r *rand.Rand, invisible bool) Task {
	// Carve a guaranteed route, then open alternative branches.
	blocked := [25]bool{}
	for i := range blocked {
		blocked[i] = r.Intn(10) < 4
	}
	x, y := 0, 0
	path := []int{0}
	for x+y < 8 {
		if y == 4 || (x < 4 && r.Intn(2) == 0) {
			x++
		} else {
			y++
		}
		path = append(path, y*5+x)
	}
	for _, i := range path {
		blocked[i] = false
	}
	a := labels(25)
	a[0] = "Start"
	a[24] = "Gate"
	for i, b := range blocked {
		if b {
			a[i] = "Wall"
		}
	}
	t := Task{Seconds: 24, Key: path, Secret: true, Card: Card{Kind: "path", Options: a, Columns: 5, Prompt: "Trace a path from Start to Gate. Shorter wins."}}
	if invisible {
		t.Seconds = 30
		t.StudyMS = 5000
		t.Study = "maze"
		for i, b := range blocked {
			if b {
				t.Study += " " + number(i+1)
				a[i] = number(i + 1)
			}
		}
		t.Prompt = "Reach the gate from memory. Avoid hidden walls."
	}
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) < 1 || m.Picks[0] != 0 {
			return Result{}, false
		}
		prev, strikes := 0, 0
		for _, k := range m.Picks[1:] {
			if abs(k%5-prev%5)+abs(k/5-prev/5) != 1 {
				return Result{}, false
			}
			if blocked[k] {
				if !invisible {
					return Result{}, false
				}
				strikes++
				continue
			}
			prev = k
		}
		if prev != 24 {
			return Result{}, true
		}
		if invisible {
			return Result{150 - strikes, true}, true
		}
		return Result{150 - len(m.Picks), true}, true
	}
	t.Bot = func(r *rand.Rand, good bool) Move {
		if good {
			return Move{Picks: slices.Clone(path)}
		}
		return Move{Picks: path[:2]}
	}
	return t
}
