package games

func prisonersDilemma() Task {
	t := Task{Card: Card{Kind: "choice", Prompt: "500 gold • Both split for 250 each. A lone thief takes all. Two thieves get zero.", Count: 1, Options: list("Split|Steal")}, Seconds: 24, Secret: true}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	return t
}
