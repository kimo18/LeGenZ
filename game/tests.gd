extends SceneTree

const Round = preload("res://round.gd")
var duel = Round.new()

func _initialize():
	seed(42)
	play(3, 2)
	assert(duel.hp == [3000, 2700])
	play(1, 1)
	assert(duel.hp == [3000, 2700])
	play(0, 2)
	assert(duel.hp == [2700, 2700])
	for i in 9:
		play(3, 0)
	assert(duel.hp == [2700, 0])
	duel.begin()
	assert(duel.hp == [3000, 3000])
	duel.start_clock(1000)
	assert(not duel.submit(1200))
	duel.selected = duel.flags[0]
	assert(duel.submit(9000))
	assert(duel.score[0] == 0 and duel.selected.is_empty())
	print("Passed scoring, draws, deadlines, duplicate locks, tower damage and reset.")
	quit()

func play(player: int, bot: int):
	duel.begin()
	var before = duel.hp.duplicate()
	for i in 3:
		var correct = duel.flags[i]
		assert(duel.flags.count(correct) == 1)
		assert(duel.choices.size() == 4 and duel.choices.has(correct))
		for name in duel.choices:
			assert(duel.choices.count(name) == 1)
		var wrong = duel.choices[0] if duel.choices[0] != correct else duel.choices[1]
		duel.start_clock(1000)
		duel.selected = correct if i < player else wrong
		duel.bot_choice = correct if i < bot else wrong
		assert(duel.submit(8999))
		assert(not duel.submit(8999))
		if i < 2:
			assert(duel.hp == before)
			assert(duel.advance())
	assert(duel.score == [player, bot])
	assert(not duel.advance())
