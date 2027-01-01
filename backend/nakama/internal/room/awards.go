package room

import (
	"math"
	"slices"
	"sort"
)

type Award struct {
	Title string
	Slots []int
}

func (r *Room) Awards() []Award {
	result := []Award{}
	best := func(name string, metric func(*Player) float64) {
		top := 0.0
		winners := []int{}
		for i, p := range r.P {
			value := metric(p)
			if value <= 0 {
				continue
			}
			if value > top+1e-9 {
				top = value
				winners = []int{i}
			} else if math.Abs(value-top) < 1e-9 {
				winners = append(winners, i)
			}
		}
		if len(winners) > 0 {
			result = append(result, Award{name, winners})
		}
	}
	accuracy := func(p *Player) float64 { return float64(p.Right) / float64(max(p.Attempts, 1)) }
	if r.Winner >= 0 {
		var total [4]int
		for _, p := range r.TeamPlayers(r.Winner) {
			for j, v := range [4]int{p.Wins, p.Assists, p.TeamRight, p.Defense} {
				total[j] += v
			}
		}
		best("Match MVP", func(p *Player) float64 {
			if p.Team() != r.Winner {
				return 0
			}
			n := 0
			score := 0.0
			for j, v := range [4]int{p.Wins, p.Assists, p.TeamRight, p.Defense} {
				if total[j] > 0 {
					score += float64(v) / float64(total[j])
					n++
				}
			}
			if n == 0 {
				return 0
			}
			return score / float64(n)
		})
		if len(result) > 0 && result[0].Title == "Match MVP" {
			top := 0.0
			for _, i := range result[0].Slots {
				top = max(top, accuracy(r.P[i]))
			}
			result[0].Slots = slices.DeleteFunc(result[0].Slots, func(i int) bool { return accuracy(r.P[i]) < top })
		}
	}
	best("Highest accuracy", func(p *Player) float64 {
		if p.Attempts < 10 {
			return 0
		}
		return accuracy(p)
	})
	best("Fastest thinker", func(p *Player) float64 {
		times := slices.Clone(p.Times)
		n := len(times)
		if n < 5 {
			return 0
		}
		sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
		median := float64(times[(n-1)/2]+times[n/2]) / 2
		return 60000 - median
	})
	best("Best farmer", func(p *Player) float64 { return float64(p.FarmGold) })
	best("Best defender", func(p *Player) float64 { return float64(p.Defense) })
	best("Best teammate", func(p *Player) float64 { return float64(p.Assists) })
	best("Best deceiver", func(p *Player) float64 { return float64(p.Decoys) })
	best("Biggest comeback", func(p *Player) float64 { return float64(p.Comeback) })
	return result
}
