package main

import "slices"

// Groups are ordered by entry time. Never break a party or mix the two pools.
func eligible(pool string, size int) bool {
	return pool == "Five" && size == 5 || pool == "SoloDuo" && (size == 1 || size == 2)
}

func lineup(waiting []*party, pool string) []*party {
	var singles, pairs, teams []*party
	for _, p := range waiting {
		if p.pool != pool {
			continue
		}
		switch len(p.ids) {
		case 5:
			teams = append(teams, p)
			if len(teams) == 2 {
				return teams
			}
		case 2:
			pairs = append(pairs, p)
		case 1:
			singles = append(singles, p)
		}
		// A side can hold at most two pairs and needs at least one single.
		n := min(4, len(pairs))
		if len(singles)+2*n < 10 {
			continue
		}
		first := min(2, n)
		result := slices.Clone(pairs[:first])
		result = append(result, singles[:5-2*first]...)
		result = append(result, pairs[first:n]...)
		return append(result, singles[5-2*first:10-2*n]...)
	}
	return nil
}
