package games

import (
	"math/rand"
	"strings"
)

var relics = list("Star|Key|Moon|Sun|Bell|Shield|Leaf|Book|Ring|Crown|Torch|Gem|Sword|Flask|Scroll|Eye|Rose|Orb|Bird|Coin")

func layout(r *rand.Rand, n int) []string {
	a := []string{}
	for _, i := range r.Perm(len(relics))[:n] {
		a = append(a, relics[i])
	}
	return a
}

func photo(r *rand.Rand) []Task {
	a := layout(r, 6)
	var out []Task
	for j, i := range r.Perm(6)[:3] {
		t := Choice(r, 6, "What was in slot "+number(i+1)+"?", a[i], a[(i+1)%6], a[(i+3)%6], a[(i+5)%6])
		if j == 0 {
			t.Seconds += 6
			t.StudyMS = 6000
			t.Study = "tiles " + strings.Join(a, "|")
		}
		out = append(out, t)
	}
	return out
}
