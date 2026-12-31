extends RefCounted

const QUESTIONS = 3
const LIMIT_MS = 8000
const MAX_HP = 3000
const DAMAGE = 300

# Simple geometric flags for offline practice. Axis, width/height and colors.
const FLAGS = {
	"Japan": ["disc", 1.5, "ffffff", "bc002d"],
	"France": ["vertical", 1.5, "002654", "ffffff", "ed2939"],
	"Italy": ["vertical", 1.5, "009246", "ffffff", "ce2b37"],
	"Ireland": ["vertical", 2.0, "169b62", "ffffff", "ff883e"],
	"Germany": ["bands", 5.0/3, "000000", "dd0000", "ffce00"],
	"Netherlands": ["bands", 1.5, "ae1c28", "ffffff", "21468b"],
	"Ukraine": ["bands", 1.5, "0057b7", "ffd700"],
	"Poland": ["bands", 1.6, "ffffff", "dc143c"],
	"Austria": ["bands", 1.5, "ed2939", "ffffff", "ed2939"],
	"Nigeria": ["vertical", 2.0, "008751", "ffffff", "008751"],
	"Bulgaria": ["bands", 5.0/3, "ffffff", "00966e", "d62612"],
	"Hungary": ["bands", 2.0, "ce2939", "ffffff", "477050"],
}

var hp := [MAX_HP, MAX_HP]
var score := [0, 0]
var flags: Array
var choices: Array
var index := 0
var answered := false
var deadline := 0
var selected := ""
var bot_choice := ""
var damage_to := -1

func begin():
	if hp.min() == 0:
		hp = [MAX_HP, MAX_HP]
	score = [0, 0]
	damage_to = -1
	flags = FLAGS.keys()
	flags.shuffle()
	flags.resize(QUESTIONS)
	index = 0
	prepare_flag()

func prepare_flag():
	answered = false
	selected = ""
	var others = FLAGS.keys()
	others.erase(flags[index])
	others.shuffle()
	choices = others.slice(0, 3)
	choices.append(flags[index])
	choices.shuffle()
	# Choose before the player acts. Each flag has a 2 in 3 chance.
	bot_choice = others[0] if randi_range(0, 2) == 0 else flags[index]

func start_clock(now: int):
	deadline = now + LIMIT_MS

func submit(now: int) -> bool:
	if answered:
		return false
	if now >= deadline:
		selected = ""
	elif not choices.has(selected):
		return false
	answered = true
	score[0] += int(selected == flags[index])
	score[1] += int(bot_choice == flags[index])
	if index == QUESTIONS - 1 and score[0] != score[1]:
		damage_to = 1 if score[0] > score[1] else 0
		hp[damage_to] = maxi(0, hp[damage_to] - DAMAGE)
	return true

func advance() -> bool:
	if not answered or index == QUESTIONS - 1:
		return false
	index += 1
	prepare_flag()
	return true
