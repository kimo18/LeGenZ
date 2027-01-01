package main

import (
	"fmt"
	"testing"
)

func TestTournament(t *testing.T) {
	c := newCup("cup")
	for i := range 40 {
		if !c.sign(fmt.Sprint(i), "Player", i/5, i%5) {
			t.Fatal(i)
		}
	}
	for i := range 7 {
		m := &c.Matches[i]
		if c.current(m.Teams[0]) != m {
			t.Fatal(i, m)
		}
		for _, w := range []int{0, 0, 0} {
			m.Room = "game"
			if !c.record("game", w) || c.record("game", w) {
				t.Fatal("duplicate")
			}
		}
		if m.Winner != m.Teams[0] || m.Wins != [2]int{2, 1} {
			t.Fatal(i, m)
		}
	}
	if c.Winner != 0 {
		t.Fatal(c.Winner)
	}
}
