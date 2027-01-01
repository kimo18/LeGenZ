package room

import (
	"slices"
	"testing"
)

func TestPrivateSketch(t *testing.T) {
	r := fresh(24)
	r.Advance(175000)
	r.Next[4] = 43
	for _, s := range []int{1, 4, 6, 9} {
		p := r.P[s]
		p.Bot = false
		p.Connected = true
		p.ID = "human" + string(rune('a'+s))
	}
	r.Partner.Volunteers = [2]bool{true, true}
	r.Advance(180000)
	p := r.P[4]
	if !r.Partner.Enabled || r.View(p).Card.Kind != "drawing" {
		t.Fatal("drawing is not ready")
	}
	c := Command{Action: "sketch", Question: p.Turns.ID, ID: "stroke", Picks: []int{15, 2048, 3011, -1, 2, 58}}
	for _, bad := range [][]int{{0}, {-1, 2}, {2, 4, -1}, {4, -1, 1}, {1, -2, 2}, {0, 65536}, make([]int, 129)} {
		invalid := c
		invalid.Picks = bad
		if r.shareSketch(p, invalid) {
			t.Fatal("invalid stroke accepted")
		}
	}
	r.Mode = "Ranked"
	if r.shareSketch(p, c) {
		t.Fatal("free drawing in ranked")
	}
	r.Mode = "Private"
	if !r.Apply(p.ID, c) || r.Apply(p.ID, c) {
		t.Fatal("stroke lock")
	}
	for i, other := range r.P {
		view := r.View(other)
		if i == 1 {
			if !slices.Equal(view.Card.Drawing, c.Picks) || !view.CanAct {
				t.Fatal("missing private sketch")
			}
		} else if view.Card != nil && len(view.Card.Drawing) != 0 {
			t.Fatal("leaked sketch to", i)
		}
	}
	view := r.View(r.P[1])
	correct := slices.Index(view.Card.Options, p.Current().Answer)
	if correct < 0 || !r.partnerCommand(r.P[1], Command{Action: "partner", Question: c.Question, Picks: []int{correct}}) || p.Turns.Score != 3 {
		t.Fatal("guess")
	}
}
