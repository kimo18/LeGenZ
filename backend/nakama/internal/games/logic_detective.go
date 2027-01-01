package games

import "math/rand"

func detective(r *rand.Rand) Task {
	names := list("Ada|Bo|Cleo")
	r.Shuffle(3, func(i, j int) { names[i], names[j] = names[j], names[i] })
	a, b, c := names[0], names[1], names[2]
	t := Choice(r, 30, "One liar. Who?\n"+a+" says the door was open. "+b+" says it was closed. "+c+" agrees with "+a+".", b, a, c)
	t.Reason = "The two agreeing witnesses cannot both be lying."
	return t
}
