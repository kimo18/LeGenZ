package games

import (
	"math/rand"
	"strings"
)

var nations = []string{
	"algeria", "angola", "benin", "botswana", "burkina faso",
	"burundi", "cabo verde", "cameroon", "central african republic", "chad",
	"comoros", "democratic republic of the congo", "republic of the congo", "cote d'ivoire", "djibouti",
	"egypt", "equatorial guinea", "eritrea", "eswatini", "ethiopia",
	"gabon", "gambia", "ghana", "guinea", "guinea-bissau",
	"kenya", "lesotho", "liberia", "libya", "madagascar",
	"malawi", "mali", "mauritania", "mauritius", "morocco",
	"mozambique", "namibia", "niger", "nigeria", "rwanda",
	"sao tome and principe", "senegal", "seychelles", "sierra leone", "somalia",
	"south africa", "south sudan", "sudan", "tanzania", "togo",
	"tunisia", "uganda", "zambia", "zimbabwe",
}

func auction() []Task {
	t := Task{Seconds: 10, Secret: true, Card: Card{Kind: "choice", Count: 1, Prompt: "How many African countries can you name? High bid plays for 400 gold.", Options: list("Pass|3|5|8|12|15")}}
	t.Check = func(m Move) (Result, bool) { return Result{}, len(m.Picks) == 1 }
	q := Task{Seconds: 30, Secret: true, Card: Card{Kind: "text", Prompt: "Name African countries, separated by commas."}}
	q.Check = func(m Move) (Result, bool) {
		valid := map[string]bool{}
		for _, n := range nations {
			valid[n] = true
		}
		aliases := map[string]string{"drc": "democratic republic of the congo", "dr congo": "democratic republic of the congo", "cape verde": "cabo verde", "ivory coast": "cote d'ivoire", "the gambia": "gambia", "swaziland": "eswatini", "côte d’ivoire": "cote d'ivoire", "côte d'ivoire": "cote d'ivoire", "são tomé and príncipe": "sao tome and principe"}
		n := 0
		for _, s := range strings.Split(strings.ToLower(m.Text), ",") {
			s = strings.TrimSpace(s)
			if a, ok := aliases[s]; ok {
				s = a
			}
			if valid[s] {
				n++
				delete(valid, s)
			}
		}
		return Result{n, n > 0}, true
	}
	q.Bot = func(r *rand.Rand, good bool) Move { return Move{Text: strings.Join(nations[:r.Intn(14)+2], ",")} }
	return []Task{t, q}
}
