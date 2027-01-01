package room

import (
	"legenz/internal/games"
	"testing"
)

func TestPhoenix(t *testing.T) {
	r := fresh(3)
	r.Advance(175000)
	r.Next[2] = 1
	r.Advance(180000)
	p := r.P[2]
	o := r.P[7]
	p.Items = []int{18}
	for i := 0; i < 3; i++ {
		r.submit(o, games.Move{Picks: o.Current().Key})
		r.Advance(r.LastWall + 8000)
	}
	r.Advance(204100)
	if p.Saved == nil || !p.Feather {
		t.Fatal("not offered")
	}
	r.submit(p, games.Move{Picks: p.Current().Key})
	r.Advance(210000)
	if p.Turns.Score <= o.Turns.Score || p.Saved != nil {
		t.Fatal("reversal")
	}
}
