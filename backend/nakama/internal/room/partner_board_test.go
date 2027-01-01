package room

import (
	"legenz/internal/games"
	"testing"
)

func TestPair(t *testing.T) {
	for _, id := range []int{42, 43, 44, 47, 48} {
		r := fresh(24)
		r.Advance(175000)
		r.Next[4] = id
		for _, i := range []int{1, 4, 6, 9} {
			r.P[i].Bot = false
			r.P[i].Connected = true
		}
		for _, i := range []int{1, 6} {
			if !r.partnerCommand(r.P[i], Command{Action: "volunteer"}) {
				t.Fatal(i)
			}
		}
		r.Advance(180000)
		p, h := r.P[4], r.P[1]
		if !r.Partner.Enabled || !r.View(h).Partner {
			t.Fatal(id)
		}
		if id == 48 {
			if !r.partnerCommand(h, Command{Question: p.Turns.ID, Picks: p.Current().Key}) || !r.View(p).CanAct {
				t.Fatal("manual")
			}
		} else {
			m := p.Current().Auto(r.R)
			if id == 44 {
				m.Picks = []int{1}
			}
			if !r.submit(p, m) {
				t.Fatal("clue", id)
			}
			answer := []int{0}
			if id == 47 {
				answer = []int{0, 1}
			}
			if !r.partnerCommand(h, Command{Question: p.Turns.ID, Picks: answer}) {
				t.Fatal("guess", id)
			}
		}
		_ = games.Names[id]
		r.Advance(220000)
	}
}
