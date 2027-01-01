package records

import "testing"

func TestPlacements(t *testing.T) {
	a := Rank{}
	for _, n := range []int{1, 1, -1, 0, 0} {
		a.Update(n)
	}
	if a.Stars != 30 {
		t.Fatal(a)
	}
	a.Update(-1)
	if a.Label(0) != "Bronze I • 4/5" {
		t.Fatal(a)
	}
	a.Games = 20
	a.Stars = 89
	a.Update(1)
	if a.Label(200) != "Grand Sage • 0 pts" {
		t.Fatal(a)
	}
	a.Update(-1)
	if a.Stars != 89 {
		t.Fatal(a)
	}
}
