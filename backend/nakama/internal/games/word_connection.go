package games

import "math/rand"

func wordConnection(r *rand.Rand) Task {
	pairs := []string{"Moon + Tide|Gravity|Heat|Time|Wind", "Needle + Cloth|Sewing|Dance|Rain|Music", "Sun + Candle|Light|Fabric|Breeze|Ice", "Lock + Piano|Keys|Storm|Fire|Ink", "Root + Leaf|Plant|Bridge|Wool|Stone", "Ink + Feather|Writing|Heat|Sky|Fuel", "Clock + River|Flow|Sleep|Stars|Tea"}
	p := list(pairs[r.Intn(len(pairs))])
	t := Choice(r, 30, "Help your partner connect "+p[0]+". Send one clue.", p[1:]...)
	t.Secret = true
	t.Check = func(m Move) (Result, bool) {
		if len(m.Picks) != 1 {
			return Result{}, false
		}
		ok := m.Picks[0] == t.Key[0]
		if ok {
			return Result{2, true}, true
		}
		return Result{}, true
	}
	return t
}
