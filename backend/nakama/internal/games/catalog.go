package games

import "math/rand"

var Names = []string{
	"", // Shared board used by farm and partner controls

	"World Explorer",    // 1
	"Timeline",          // 2
	"Higher or Lower",   // 3
	"Who Am I?",         // 4
	"Anime War",         // 5
	"Football Masters",  // 6
	"Science Lab",       // 7
	"Movie Detective",   // 8
	"Closest Wins",      // 9
	"Knowledge Auction", // 10

	"Chess in One",       // 11
	"Escape Route",       // 12
	"Secret Code",        // 13
	"Resource Empire",    // 14
	"Prisoner's Dilemma", // 15
	"Risk Management",    // 16
	"Number Sequence",    // 17
	"Territory War",      // 18
	"Logic Detective",    // 19
	"Last Stone",         // 20

	"Photographic Memory", // 21
	"Missing Object",      // 22
	"Follow the Target",   // 23
	"Memory Grid",         // 24
	"Sequence Master",     // 25
	"Spot the Difference", // 26
	"Face Recognition",    // 27
	"Invisible Maze",      // 28
	"Witness",             // 29
	"Card Hunter",         // 30

	"Math Blitz",       // 31
	"Color Clash",      // 32
	"Typing Duel",      // 33
	"Word Scramble",    // 34
	"Quick Draw",       // 35
	"Pattern Breaker",  // 36
	"True or False",    // 37
	"Target Rush",      // 38
	"Reverse Controls", // 39
	"Countdown",        // 40

	"Two Truths, One Lie", // 41
	"Forbidden Words",     // 42
	"Draw and Guess",      // 43
	"Blind Navigator",     // 44
	"Bluff Master",        // 45
	"Secret Agent",        // 46
	"Word Connection",     // 47
	"Bomb Defusal",        // 48
	"Broken Telephone",    // 49
	"Consensus",           // 50

	"Kingdom Wars",          // 51
	"Protect the President", // 52
}

func Role(id int) int {
	if id == 51 {
		return 1
	}
	if id == 46 || id == 49 || id == 50 || id == 52 {
		return 5
	}
	if id < 1 || id > 50 {
		return -1
	}
	return []int{2, 1, 0, 3, 4}[(id-1)/10]
}

func Set(r *rand.Rand, id int) []Task {
	var a []Task
	repeat := func(n int, f func(*rand.Rand) Task) []Task {
		for range n {
			a = append(a, f(r))
		}
		return a
	}
	switch id {
	case 1:
		return worldExplorer(r, 3)
	case 2:
		return []Task{timeline(r)}
	case 3:
		return repeat(4, higher)
	case 4:
		return []Task{identity(r)}
	case 5, 6, 7, 8:
		return Quiz(r, id, 3)
	case 9:
		return []Task{closestWins(r)}
	case 10:
		return auction()
	case 11:
		return []Task{chess(r)}
	case 12, 28, 44:
		t := maze(r, id == 28)
		if id == 44 {
			t.Seconds = 30
			t.Prompt = "Guide your runner from Start to Gate by tapping each step."
		}
		return []Task{t}
	case 13:
		return []Task{secretCode(r)}
	case 14:
		return []Task{Empire(10), Empire(10)}
	case 15:
		return []Task{prisonersDilemma()}
	case 16:
		return risk(r)
	case 17:
		return repeat(2, pattern)
	case 18:
		b := make([]int, 25)
		b[0] = 1
		b[24] = 2
		return []Task{Territory(b, 0)}
	case 19:
		return []Task{detective(r)}
	case 20:
		return []Task{Stones(8)}
	case 21:
		return photo(r)
	case 22:
		return []Task{missing(r)}
	case 23:
		return []Task{track(r)}
	case 24:
		return repeat(2, memoryGrid)
	case 25:
		return []Task{sequence(r, 3), sequence(r, 4), sequence(r, 5)}
	case 26:
		return []Task{spot(r)}
	case 27:
		return []Task{faces(r)}
	case 29:
		return witness(r)
	case 30:
		return []Task{Cards(nil, nil)}
	case 31:
		return repeat(100, mathBlitz)
	case 32:
		return repeat(8, colorClash)
	case 33:
		return []Task{typing(r)}
	case 34:
		return wordScramble(r)
	case 35:
		return repeat(6, quick)
	case 36:
		return repeat(4, odd)
	case 37:
		return repeat(100, truth)
	case 38:
		return repeat(25, targets)
	case 39:
		return repeat(8, reverse)
	case 40:
		return []Task{countdown(r)}
	case 41:
		return twoTruths(r)
	case 42:
		return forbidden(r)
	case 43:
		return []Task{drawing(r)}
	case 45:
		return bluffMaster(r)
	case 47:
		return []Task{wordConnection(r)}
	case 48:
		return repeat(3, defusal)
	case 51:
		return []Task{Allocate(100, "North|Central|South", 30)}
	}
	return nil
}
