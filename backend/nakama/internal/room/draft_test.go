package room

import (
	"legenz/internal/games"
	"testing"
)

func TestTwoFavoritesRemainAfterRepeat(t *testing.T) {
	r := fresh(41)
	for id := 4; id <= 10; id++ {
		r.Banned[id] = true
	}
	r.P[2].Favorite = 1
	r.P[7].Favorite = 2
	r.Previous[2] = 3
	r.Repeat[2] = 2
	for range 300 {
		if v := r.draw(2); v != 1 && v != 2 {
			t.Fatal(v)
		}
	}
}

func TestPurchaseLimits(t *testing.T) {
	r := fresh(32)
	r.Advance(70000)
	p := r.P[2]
	p.Gold = 1560
	buy := func(item int) bool { return r.shop(p, Command{Action: "buy", Value: item}) }
	if !buy(0) || !buy(8) || p.Gold != 360 || p.owns(0) {
		t.Fatal(p.Gold, p.Items)
	}
	if !r.shop(p, Command{Action: "undo"}) || p.Gold != 1260 || !p.owns(0) {
		t.Fatal("undo component")
	}
	if !buy(34) || buy(35) || buy(18) || buy(-1) || buy(40) {
		t.Fatal("limits")
	}
	p.Gold = 40000
	for _, id := range []int{1, 2, 3, 4, 5} {
		if !buy(id) {
			t.Fatal(id)
		}
	}
	if buy(6) {
		t.Fatal("seventh slot")
	}
}

func TestBansAndRoleSwaps(t *testing.T) {
	r := fresh(31)
	a := r.P[2]
	if !r.move(a, 0) || a.Role() != 0 || r.move(a, 7) {
		t.Fatal("swap")
	}
	r.Advance(15000)
	for i := range 7 {
		if !r.draft(r.P[i], Command{Action: "ban", Value: 21 + i}) {
			t.Fatal("ban", i)
		}
	}
	if r.draft(r.P[7], Command{Action: "ban", Value: 28}) {
		t.Fatal("pool too small")
	}
	for _, id := range r.legal(0) {
		if games.Role(id) != 0 || r.Banned[id] {
			t.Fatal(id)
		}
	}
}

func TestGankAndRewards(t *testing.T) {
	r := fresh(50)
	r.Advance(175000)
	r.Next[2] = 1
	h := r.P[1]
	h.Bot = false
	h.Connected = true
	if !r.cast(h, Command{Action: "power", Value: 0, Target: 2}) {
		t.Fatal("gank rejected")
	}
	r.Advance(180000)
	p := r.P[2]
	a, b := r.View(h), r.View(p)
	if a.Question != b.Question || a.Target != 2 {
		t.Fatal("not seeing same board")
	}
	if !r.suggest(h, Command{Question: b.Question, Target: 2, Value: 0}) || p.Turns.Locked {
		t.Fatal("helper locked")
	}
	before := h.Gold
	r.submit(p, games.Move{Picks: p.Current().Key})
	r.Advance(220000)
	if h.Gold-before != 75 || r.S[1].HP[1] != 2625 {
		t.Fatal(h.Gold-before, r.S[1].HP[1])
	}
}

func TestOvertime(t *testing.T) {
	r := fresh(33)
	r.Advance(120000)
	r.Minute = 31
	r.Phase = "Plan"
	r.transition()
	if !r.Final || r.Event != "Final quiz" {
		t.Fatal("tiebreak")
	}
	for _, p := range r.P {
		p.Bot = false
		p.Connected = true
	}
	r.Advance(160000)
	if !r.Done || r.Winner != -1 {
		t.Fatal("final tie")
	}
}

func TestBotSecrecy(t *testing.T) {
	r := fresh(32)
	r.Advance(175000)
	r.P[0].Bot = false
	r.P[0].Connected = true
	r.Next[0] = 24
	r.Advance(180000)
	a := r.View(r.P[0])
	if a.Card.Study == "" || a.CanAct {
		t.Fatal(a.Card)
	}
	r.Advance(184000)
	b := r.View(r.P[0])
	if b.Card.Study != "" || !b.CanAct {
		t.Fatal(b.Card)
	}
}
