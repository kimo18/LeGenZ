package records

import "fmt"

type Rank struct {
	Games, Wins, Draws, Stars int
	Badge                     string
}

func (a *Rank) Update(outcome int) {
	a.Games++
	if outcome > 0 {
		a.Wins++
	} else if outcome == 0 {
		a.Draws++
	}
	if a.Games == 5 {
		a.Stars = []int{0, 5, 15, 30, 40, 45}[a.Wins+a.Draws/2]
	}
	if a.Games > 5 {
		a.Stars = max(0, a.Stars+outcome)
	}
	a.Badge = a.Label(0)
}

func (a Rank) Label(place int) string {
	if a.Games < 5 {
		return fmt.Sprintf("Placement %d/5", a.Games)
	}
	if a.Stars >= 90 {
		name := "Master"
		if a.Games >= 20 && place > 0 {
			if place <= 200 {
				name = "Grand Sage"
			} else if place <= 1000 {
				name = "Grandmaster"
			}
		}
		return fmt.Sprintf("%s • %d pts", name, (a.Stars-90)*20)
	}
	return fmt.Sprintf("%s %s • %d/5", []string{"Iron", "Bronze", "Silver", "Gold", "Platinum", "Diamond"}[a.Stars/15], []string{"III", "II", "I"}[a.Stars/5%3], a.Stars%5)
}
