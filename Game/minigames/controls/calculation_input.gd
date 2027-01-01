extends ChallengeInput
var pool: Array = []
var trail: Array = []
var part: Array = []
var area: VBoxContainer
var equation: Label


func controls() -> void:
	for i in 4:
		pool.append(int(card.Options[i]))
	area = UI.col(self)
	equation = UI.label(self, "", 24, UI.GOLD)
	UI.space(self)
	build_actions("Submit result")
	UI.button(actions, "Undo", undo, 140)
	redraw()


func redraw() -> void:
	UI.clear(area)
	var row := UI.row(area)
	for i in pool.size():
		UI.button(row, str(pool[i]), pick.bind(i), 0, not part.is_empty() and part[0] == i, 80, 28).disabled = (
			part.size() == 1 or pool.size() == 1
		)
	var ops := UI.row(area)
	for i in range(4, 8):
		UI.button(ops, card.Options[i], pick.bind(i), 0, part.size() == 2 and part[1] == i, 62, 28).disabled = (
			part.size() != 1
		)
	confirm.disabled = pool.size() != 1
	equation.text = (
		"Result  %d" % pool[0]
		if pool.size() == 1
		else "Select two numbers with an operator between them."
	)
	if part.size() == 2:
		equation.text = str(pool[part[0]]) + " " + card.Options[part[1]] + " …"


func pick(i: int) -> void:
	if part.size() < 2:
		part.append(i)
	elif i != part[0]:
		var v := int(pool[part[0]])
		var b := int(pool[i])
		match part[1]:
			4:
				v += b
			5:
				v -= b
			6:
				v *= b
			7:
				if b == 0 or v % b != 0:
					Session.problem.emit("Division has to be exact.")
					return
				v = v / b
		trail.append(pool.duplicate())
		pool[part[0]] = v
		pool.remove_at(i)
		selected.append_array(part)
		selected.append(i)
		part.clear()
	redraw()


func undo() -> void:
	if not part.is_empty():
		part.pop_back()
	elif not trail.is_empty():
		pool = trail.pop_back()
		selected.resize(selected.size() - 3)
	redraw()
