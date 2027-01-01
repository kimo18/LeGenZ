package games

import "math/rand"

func identity(r *rand.Rand) Task {
	clues := []string{
		"Ada Lovelace|I wrote extensive notes on an engine.|My associate was Charles Babbage.|My notes include a computer algorithm.",
		"Marie Curie|I was born in Warsaw.|I studied radioactivity.|I won Nobels in both physics and chemistry.",
		"Isaac Newton|I worked with prisms.|I studied gravitation.|My three laws describe motion.",
		"Albert Einstein|I worked at a patent office.|I studied the photoelectric effect.|I developed relativity.",
		"Galileo Galilei|I was born in Pisa.|I studied falling bodies.|I observed four moons of Jupiter.",
		"Amelia Earhart|I was born in Kansas.|I flew across oceans.|I was the first woman to fly solo across the Atlantic.",
	}
	ids := r.Perm(len(clues))
	p := list(clues[ids[0]])
	t := Choice(r, 24, p[1], p[0], list(clues[ids[1]])[0], list(clues[ids[2]])[0], list(clues[ids[3]])[0])
	t.Clue = p[2] + "|" + p[3]
	return t
}
