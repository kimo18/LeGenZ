package main

import (
	"fmt"
	"testing"
)

func TestPartyRules(t *testing.T) {
	for n := 0; n <= 6; n++ {
		if eligible("Five", n) != (n == 5) || eligible("SoloDuo", n) != (n == 1 || n == 2) || eligible("other", n) {
			t.Fatal(n)
		}
	}
	s := newSocial()
	for _, id := range []string{"a", "b", "c"} {
		s.groups[id] = &party{ids: []string{id}}
		s.seen[id] = 1
	}
	if s.change("b", "accept", "a", "", 1) == nil {
		t.Fatal("accepted without invite")
	}
	if s.change("a", "invite", "b", "", 1) != nil || s.change("b", "accept", "a", "", 2) != nil {
		t.Fatal("duo")
	}
	if s.change("b", "queue", "", "SoloDuo", 2) == nil || s.change("a", "queue", "", "Five", 2) == nil {
		t.Fatal("invalid leader or size")
	}
	if s.change("a", "queue", "", "SoloDuo", 2) != nil || s.change("a", "queue", "", "SoloDuo", 2) == nil {
		t.Fatal("duplicate")
	}
	if s.change("a", "invite", "c", "", 2) == nil {
		t.Fatal("party changed mid search")
	}
	s.seen["b"] = 22
	s.expire(27)
	if len(s.waiting) != 0 || len(s.groups["b"].ids) != 1 || s.groups["b"].ids[0] != "b" {
		t.Fatal("stale party")
	}
}
func TestLineup(t *testing.T) {
	for pairs := 0; pairs <= 6; pairs++ {
		for singles := 0; singles <= 10; singles++ {
			q := []*party{{pool: "Five", ids: make([]string, 5)}}
			for i := range pairs + singles {
				ids := []string{fmt.Sprint(i)}
				if i < pairs {
					ids = append(ids, "d"+fmt.Sprint(i))
				}
				q = append(q, &party{pool: "SoloDuo", ids: ids})
			}
			result := lineup(q, "SoloDuo")
			if (len(result) > 0) != (singles+2*min(4, pairs) >= 10) {
				t.Fatal(singles, pairs)
			}
			seen := map[string]bool{}
			for _, p := range result {
				if p.pool != "SoloDuo" || len(seen)%5+len(p.ids) > 5 {
					t.Fatal("split or mixed")
				}
				for _, id := range p.ids {
					if seen[id] {
						t.Fatal("duplicate")
					}
					seen[id] = true
				}
			}
			if len(result) > 0 && len(seen) != 10 {
				t.Fatal("incomplete")
			}
		}
	}
}
