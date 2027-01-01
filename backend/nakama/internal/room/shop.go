package room

import (
	"fmt"
	"slices"
)

type Item struct {
	Name   string
	Price  int
	Effect string
	CD     int
	Parts  []int
}

var Items = []Item{
	{"Pocket Watch", 300, "+1 second on eligible questions", 0, nil},
	{"Lucky Coin", 350, "+8% farm gold", 0, nil},
	{"Wooden Shield", 300, "Reduce your incoming hit by 8%", 0, nil},
	{"Scholar's Glasses", 400, "Hide one wrong option every fourth question", 0, nil},
	{"Energy Battery", 350, "Ability cooldowns −5%", 0, nil},
	{"Memory Chip", 400, "See a memory clue for 0.5s longer", 0, nil},
	{"Training Manual", 350, "+10% XP before level 10", 0, nil},
	{"Sharp Pencil", 300, "+5% damage after scoring", 0, nil},
	{"Chronometer", 1200, "Add 3 seconds", 60, []int{0, 4}},
	{"Double Mind", 1500, "Retry one wrong private choice", 90, []int{3}},
	{"Gold Printer", 1400, "+20% farm gold instead of Coin", 0, []int{1}},
	{"Mind Barrier", 1300, "Block a hostile cast every 90s", 0, []int{2}},
	{"Predator Lens", 1500, "Preview the next rival game", 90, nil},
	{"Combo Engine", 1600, "Three in a row give +10% on your next win", 0, []int{7}},
	{"Neural Accelerator", 1400, "Ability cooldowns −15%", 0, []int{4}},
	{"Guardian Armor", 1500, "Reduce your incoming hit by 20%", 0, []int{2}},
	{"Eye of Wisdom", 3200, "Remove two wrong options", 75, []int{3}},
	{"Time Manipulator", 3500, "Add up to four seconds", 120, []int{8, 14}},
	{"Phoenix Feather", 3000, "One five-second reversal challenge per match", 0, nil},
	{"Crown of Knowledge", 3600, "+3% damage per new category won, up to 15%", 0, nil},
	{"Mirror of Revenge", 3300, "Reflect 35% of actual HP lost", 0, nil},
	{"Book of Fate", 3400, "Redraw your next eligible game", 180, nil},
	{"Soul Link", 3100, "Give a friend 20% of your bonus gold", 1, nil},
	{"Executioner's Blade", 3500, "+30% against low towers", 0, nil},
	{"Oracle's Orb", 3400, "Preview three upcoming games", 5, nil},
	{"Infinity Engine", 3800, "Every fifth correct step charges a double hit", 0, []int{13}},
	{"Smoke Screen", 1200, "Hide a rival preview for 15s", 90, nil},
	{"Scrambler", 1500, "Shuffle upcoming choices", 75, nil},
	{"Silence", 1800, "Block abilities for 10s", 120, nil},
	{"Time Thief", 1800, "Take up to two seconds", 100, nil},
	{"False Signal", 1300, "Send a decoy preview for 10s", 90, nil},
	{"EMP", 2600, "Block active equipment for 8s", 150, nil},
	{"Curse of Doubt", 2200, "Add a fifth distractor", 120, nil},
	{"Saboteur's Mask", 2500, "Block farm bonuses for 30s", 150, nil},
	{"Hint Potion", 100, "Show a clue", 0, nil},
	{"Extra Time", 150, "Add three seconds", 0, nil},
	{"Cleanse", 150, "Remove one hostile effect", 0, nil},
	{"Scout Ward", 100, "Reveal enemy route during planning", 0, nil},
	{"Protection Potion", 200, "Block one cast within a minute", 0, nil},
	{"Emergency Repair", 250, "Repair 100 HP on a standing tower", 0, nil},
}

type Purchase struct {
	Items        []int
	Supply, Cost int
}

func (p *Player) owns(id int) bool { return slices.Contains(p.Items, id) || p.Supply == id && id >= 34 }
func (p *Player) quote(id int) (int, []int) {
	cost := Items[id].Price
	a := slices.Clone(p.Items)
	for _, part := range Items[id].Parts {
		if i := slices.Index(a, part); i >= 0 {
			cost -= Items[part].Price
			a = slices.Delete(a, i, i+1)
		}
	}
	return cost, a
}

func (r *Room) shop(p *Player, c Command) bool {
	if r.Phase != "Loadout" && r.Phase != "Farm" && r.Phase != "Plan" {
		return false
	}
	id := c.Value
	if c.Action == "undo" {
		u := p.Undo
		if u == nil {
			return false
		}
		p.Gold += u.Cost
		p.Supply = u.Supply
		p.Items = u.Items
		p.Undo = nil
		return true
	}
	if id < 0 || id >= len(Items) {
		return false
	}
	if c.Action == "sell" {
		if !p.owns(id) {
			return false
		}
		if id >= 34 {
			p.Supply = -1
		} else {
			i := slices.Index(p.Items, id)
			p.Items = slices.Delete(p.Items, i, i+1)
		}
		p.Gold += Items[id].Price / 2
		p.Undo = nil
		if id == 22 {
			p.Link = -1
		}
		return true
	}
	if p.owns(id) || id == 18 && p.Feather {
		return false
	}
	cost, gear := p.quote(id)
	if p.Gold < cost || id < 34 && len(gear) >= 6 || id >= 34 && p.Supply != -1 {
		return false
	}
	p.Undo = &Purchase{slices.Clone(p.Items), p.Supply, cost}
	p.Gold -= cost
	if id >= 34 {
		p.Supply = id
	} else {
		p.Items = append(gear, id)
	}
	r.notify(p, fmt.Sprintf("%s • −%d G", Items[id].Name, cost))
	return true
}
