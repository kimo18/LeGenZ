package room

import (
	"encoding/json"
	"fmt"
	"legenz/internal/games"
	"math/rand"
	"testing"
)

// One simulated 100 ms update of ten independent rooms. Include private JSON
// serialization every other tick, just like the Nakama adapter. No sockets.
func BenchmarkHundredSeats(b *testing.B) {
	rooms := make([]*Room, 10)
	for i := range rooms {
		r := fresh(int64(i))
		r.P[2].Bot = true
		r.P[7].Bot = true
		r.Advance(180000)
		rooms[i] = r
	}
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		for i, r := range rooms {
			if r.Done {
				r = fresh(int64(i + n))
				r.P[2].Bot = true
				r.P[7].Bot = true
				r.Advance(180000)
				rooms[i] = r
			}
			r.Advance(r.LastWall + 100)
			if n%2 == 0 {
				for _, p := range r.P {
					if _, err := json.Marshal(r.View(p)); err != nil {
						b.Fatal(err)
					}
				}
			}
		}
	}
}

func TestHumanSimulation(t *testing.T) {
	for i := range 10 {
		r := New(Config{Mode: "Ranked", Owner: "0", Seed: int64(i)}, 0)
		for j := range 10 {
			r.Join(fmt.Sprint(j), "Player", j)
		}
		r.start(r.P[0])
		for _, p := range r.P {
			r.ready(p)
		}
		rng := rand.New(rand.NewSource(int64(i * 19)))
		r.Advance(120000)
		for step := 0; !r.Done && step <= 19600; step++ {
			r.Advance(r.LastWall + 100)
			if step%10 != 0 {
				continue
			}
			for j, p := range r.P {
				if p.Gold < 0 || len(p.Items) > 6 || p.Slot != j {
					t.Fatal("player invariant", p)
				}
				if step == 10 && j == 7 {
					r.Leave(p.ID)
					if p.Connected {
						t.Fatal("disconnect did not take effect")
					}
				}
				if step == 40 && j == 7 {
					if !r.Join(p.ID, p.Name, j) {
						t.Fatal("rejoin")
					}
				}
				if !p.Connected || p.Busy() || p.Turns.StudyUntil > r.Now {
					continue
				}
				pick := p.Current().Auto(rng)
				if p.Turns.Game == 38 {
					pick = games.Move{Picks: []int{rng.Intn(5)}}
				}
				c := Command{ID: fmt.Sprint(step), Action: "answer", Question: p.Turns.ID, Picks: pick.Picks, Text: pick.Text}
				r.Apply(p.ID, c)
				if r.Apply(p.ID, c) {
					t.Fatal("replay")
				}
			}
		}
		if !r.Done {
			t.Fatal("clock did not stop", i, r.Phase)
		}
	}
}
