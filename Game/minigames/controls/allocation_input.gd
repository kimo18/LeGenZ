extends ChallengeInput
var values: Array[SpinBox] = []
var balance: Label


func controls() -> void:
	for i in 3:
		var h := UI.row(self)
		UI.label(h, card.Options[i], 23, UI.CREAM, true)
		var spin := SpinBox.new()
		spin.max_value = card.Budget
		spin.custom_minimum_size = Vector2(244, 70)
		spin.get_line_edit().add_theme_font_size_override("font_size", 25)
		h.add_child(spin)
		values.append(spin)
		spin.value_changed.connect(recount)
		UI.button(h, "−", adjust.bind(i, -1), 70)
		UI.button(h, "+", adjust.bind(i, 1), 70)
		if card.Budget == 100:
			UI.button(h, "+10", adjust.bind(i, 10), 90)
	balance = UI.label(self, "", 21, UI.GOLD)
	UI.space(self)
	build_actions("Confirm allocation")
	recount(0)


func adjust(i: int, amount: int) -> void:
	values[i].value += amount


func recount(_amount: float) -> void:
	var left := int(card.Budget)
	for spin in values:
		left -= int(spin.value)
	balance.text = "%d remaining" % left
	confirm.disabled = left != 0


func commit() -> void:
	if not pending and not confirm.disabled and Nav.panel.is_empty():
		pending = true
		submitted.emit([], "%d|%d|%d" % [values[0].value, values[1].value, values[2].value])
