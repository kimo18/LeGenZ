package games

import (
	"math/rand"
	"strings"
)

func witness(r *rand.Rand) []Task {
	a := list("Atlas|Luna|Nova|Merlin")
	r.Shuffle(4, func(i, j int) { a[i], a[j] = a[j], a[i] })
	b := layout(r, 4)
	c := list("Market|Harbor|Bridge|Castle")
	r.Shuffle(4, func(i, j int) { c[i], c[j] = c[j], c[i] })
	t := Choice(r, 12, "Who gave the object?", a...)
	t.StudyMS = 6000
	t.Study = strings.Join([]string{a[0], "passes the", b[0], "to", a[1], "at the", c[0]}, " ")
	return []Task{t, Choice(r, 6, "Which object changed hands?", b...), Choice(r, 6, "Where did it happen?", c...)}
}
