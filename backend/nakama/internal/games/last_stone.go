package games

func Stones(count int) Task {
	t := Task{Seconds: 4, Secret: true, Card: Card{Kind: "choice", Count: 1, Options: labels(min(3, count)), Prompt: number(count) + " stones • Take 1–3. Taking the last loses."}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	return t
}
