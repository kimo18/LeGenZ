package games

import "math/rand"

// A visual description is independent of the country ID. Godot draws the
// geometry without maintaining a client-side mapping to correct answers.
var flags = [][3]string{
	{"Japan", "circle ffffff bc002d 50", "East Asia"},
	{"Bangladesh", "circle 006a4e f42a41 45", "South Asia"},
	{"Palau", "circle 4aadd6 ffde00 44", "Pacific islands"},
	{"France", "vertical 002395 ffffff ed2939", "Western Europe"},
	{"Italy", "vertical 009246 ffffff ce2b37", "Southern Europe"},
	{"Ireland", "vertical 169b62 ffffff ff883e", "An island in Europe"},
	{"Belgium", "vertical 171717 fdda24 ef3340", "Western Europe"},
	{"Germany", "horizontal 161616 dd0000 ffce00", "Central Europe"},
	{"Netherlands", "horizontal ae1c28 ffffff 21468b", "Western Europe"},
	{"Austria", "horizontal ed2939 ffffff ed2939", "Central Europe"},
	{"Poland", "horizontal ffffff dc143c", "Central Europe"},
	{"Ukraine", "horizontal 0057b7 ffd700", "Eastern Europe"},
	{"Estonia", "horizontal 0072ce 151515 ffffff", "Baltic region"},
	{"Lithuania", "horizontal ffbe00 006a44 c1272d", "Baltic region"},
	{"Bulgaria", "horizontal ffffff 00966e d62612", "Balkan Peninsula"},
	{"Nigeria", "vertical 008753 ffffff 008753", "West Africa"},
	{"Hungary", "horizontal ce2939 ffffff 477050", "Central Europe"},
	{"Gabon", "horizontal 009e60 fcd116 3a75c4", "Central Africa"},
	{"Sierra Leone", "horizontal 1eb53a ffffff 0072c6", "West Africa"},
	{"Mali", "vertical 14b53a fcd116 ce1126", "West Africa"},
	{"Romania", "vertical 002b7f fcd116 ce1126", "Eastern Europe"},
	{"Armenia", "horizontal d90012 0033a0 f2a800", "South Caucasus"},
	{"Russia", "horizontal ffffff 0039a6 d52b1e", "Eurasia"},
	{"Yemen", "horizontal ce1126 ffffff 171717", "Arabian Peninsula"},
}

func worldExplorer(r *rand.Rand, n int) []Task {
	var out []Task
	for _, i := range r.Perm(len(flags))[:n] {
		f := flags[i]
		names := []string{f[0]}
		for _, j := range r.Perm(len(flags)) {
			if j != i {
				names = append(names, flags[j][0])
			}
			if len(names) == 4 {
				break
			}
		}
		t := Choice(r, 8, "Which country flies this flag?", names...)
		t.Art = f[1]
		t.Clue = f[2]
		t.Reason = f[0] + " • " + f[2]
		out = append(out, t)
	}
	return out
}
