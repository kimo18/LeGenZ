package room

import (
	"encoding/json"
	"fmt"
	"legenz/internal/games"
	"math/rand"
	"strings"
	"testing"
)

func fresh(seed int64) *Room {
	r := New(Config{Seed: seed, Mode: "Private", Owner: "alice"}, 0)
	r.Join("alice", "Alice", 2)
	r.Join("bob", "Bob", 7)
	r.start(r.P[2])
	return r
}

func TestGuide(t *testing.T) {
	r := fresh(7)
	r.Advance(70000)
	p := r.P[2]
	if !r.Apply("alice", Command{ID: "buy", Action: "buy", Value: 0}) || p.Gold != 100 {
		t.Fatal("watch")
	}
	if r.Apply("alice", Command{ID: "buy", Action: "sell", Value: 0}) {
		t.Fatal("replayed transaction")
	}
	r.Advance(120000)
	if r.Phase != "Farm" {
		t.Fatal(r.Phase)
	}
	for i := range 6 {
		q := p.Current()
		c := Command{Action: "answer", ID: fmt.Sprint(i), Question: p.Turns.ID, Picks: q.Key}
		if !r.Apply("alice", c) || r.Apply("alice", c) {
			t.Fatal("lock")
		}
		r.Advance(r.LastWall + 5000)
	}
	if p.Gold != 220 {
		t.Fatal(p.Gold)
	}
	r.Next = [5]int{24, 20, 1, 31, 41}
	r.Advance(180000)
	for i := range 3 {
		for _, s := range []int{2, 7} {
			pl := r.P[s]
			if i < 2 || s == 2 {
				if !r.submit(pl, games.Move{Picks: pl.Current().Key}) {
					t.Fatal("flag")
				}
			}
		}
		r.Advance(r.LastWall + 8000)
	}
	if r.S[1].HP[1] != 3000 {
		t.Fatal("early settlement")
	}
	r.P[1].Route = 2
	r.P[6].Route = 2
	r.Advance(220000)
	if p.Gold != 370 || p.XP != 160 || r.S[1].HP[1] != 2700 {
		t.Fatal(p.Gold, p.XP, r.S[1].HP)
	}
}

func TestDeadlinePrivacyAndReconnect(t *testing.T) {
	r := fresh(5)
	r.Advance(120000)
	p := r.P[2]
	c := Command{ID: "1", Action: "answer", Question: p.Turns.ID, Picks: p.Current().Key}
	r.Advance(125000)
	if r.Apply("alice", c) {
		t.Fatal("stale")
	}
	r.Next[2] = 9
	r.Advance(180000)
	if !r.submit(p, games.Move{Text: "87654321"}) {
		t.Fatal("guess")
	}
	raw, _ := json.Marshal(r.View(r.P[7]))
	for _, s := range []string{"87654321", "Answer", "Key", "Tasks", "Seed", "alice"} {
		if strings.Contains(string(raw), s) {
			t.Fatal("leaked", s)
		}
	}
	r.Leave("alice")
	r.Advance(181000)
	if !r.Join("alice", "Other", 3) || p.Slot != 2 || !p.Turns.Locked {
		t.Fatal("resume")
	}
	r.Leave("alice")
	r.Advance(271000)
	if r.Join("alice", "Alice", 2) {
		t.Fatal("expired")
	}
}

func TestDamage(t *testing.T) {
	r := fresh(4)
	r.S[1].HP[1] = 1800
	r.P[7].Items = []int{15}
	r.shield(1, 1, 60, 10000)
	r.damage([]Hit{{Attacker: 2, Defender: 7, Lane: 1, Base: 300, Bonus: 20}})
	if r.S[1].HP[1] != 1572 {
		t.Fatal(r.S[1])
	}
	r.S[1].HP[2] = 10
	r.damage([]Hit{{3, 8, 2, 150, 0, false, false}, {4, 9, 2, 150, 0, false, false}})
	if r.S[1].HP[3] != 5000 || r.P[2].Gold != 600 {
		t.Fatal("overkill or repeated gold")
	}
	r.damage([]Hit{{3, 8, 2, 150, 0, false, false}})
	if r.S[1].HP[3] != 4850 {
		t.Fatal("open bridge")
	}
}

func TestAllDecks(t *testing.T) {
	for id := 1; id < len(games.Names); id++ {
		role := games.Role(id)
		if role >= 5 {
			continue
		}
		t.Run(games.Names[id], func(t *testing.T) {
			r := fresh(int64(id))
			r.Advance(179900)
			r.Next[role] = id
			r.P[2].Bot = true
			r.P[7].Bot = true
			for i := range 403 {
				r.Advance(180000 + int64(i)*100)
				for _, p := range r.P {
					r.View(p)
				}
			}
			if r.Phase != "Farm" {
				t.Fatal(r.Phase)
			}
		})
	}
}

func TestTenRooms(t *testing.T) {
	for seed := range 10 {
		r := fresh(int64(seed))
		r.P[2].Bot = true
		r.P[7].Bot = true
		r.Advance(120000 + 1960000)
		if !r.Done || r.Elapsed() > 1960000 {
			t.Fatal(seed, r.Phase, r.Now)
		}
		for _, s := range r.S {
			for _, hp := range s.HP {
				if hp < 0 {
					t.Fatal(hp)
				}
			}
		}
	}
}

func TestBadMoves(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for id := 1; id < len(games.Names); id++ {
		for _, q := range games.Set(rng, id) {
			for range 30 {
				m := games.Move{Text: "9e999"}
				for range rng.Intn(10) {
					m.Picks = append(m.Picks, rng.Intn(12)-1)
				}
				q.Grade(m)
			}
		}
	}
}
