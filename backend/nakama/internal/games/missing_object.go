package games

import (
	"math/rand"
	"strings"
)

func missing(r *rand.Rand) Task {
	a := layout(r, 11)
	k := r.Intn(8)
	kept := []string{}
	for i, s := range a[:8] {
		if i != k {
			kept = append(kept, s)
		}
	}
	t := Choice(r, 20, "Which object disappeared?\n"+strings.Join(kept, " · "), a[k], a[8], a[9], a[10])
	t.Study = "tiles " + strings.Join(a[:8], "|")
	t.StudyMS = 6000
	return t
}
