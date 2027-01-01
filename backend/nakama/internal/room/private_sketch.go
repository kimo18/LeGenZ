package room

import "slices"

// A private drawing is a list of 8-bit X/Y coordinates packed into a single
// integer. -1 separates strokes. It never enters a receipt or public feed.
func (r *Room) shareSketch(p *Player, c Command) bool {
	q := &p.Turns
	if r.Mode != "Private" || r.Phase != "Duel" || !r.Partner.Enabled || p.Role() != 4 || q.Game != 43 ||
		q.ID != c.Question || p.Current() == nil || q.Locked || r.Now >= q.Deadline || r.Now >= q.Limit || len(c.Picks) < 2 || len(c.Picks) > 128 {
		return false
	}
	stroke := 0
	for _, point := range c.Picks {
		if point == -1 {
			if stroke < 2 {
				return false
			}
			stroke = 0
		} else {
			if point < 0 || point > 65535 {
				return false
			}
			stroke++
		}
	}
	if stroke < 2 {
		return false
	}
	side := p.Team()
	r.Partner.Drawing[side] = slices.Clone(c.Picks)
	r.Partner.Call[side] = "Sketch"
	q.Locked = true
	q.LockedAt = r.Now
	q.DoneCount++
	return true
}
