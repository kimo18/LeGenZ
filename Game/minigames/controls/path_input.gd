extends ChallengeInput
var buttons: Array[Button] = []
var status: Label


func controls() -> void:
	var g := UI.grid(self, 5, 6)
	selected = [0]
	for i in 25:
		var b := UI.button(g, card.Options[i], step.bind(i), 0, false, 54, 18)
		b.disabled = card.Options[i] == "Wall"
		buttons.append(b)
	build_actions("Submit path")
	UI.button(actions, "Backtrack", undo, 150)
	status = UI.label(actions, "", 18, UI.MUTED, true)
	paint()


func step(i: int) -> void:
	var prev := int(selected.back())
	if (
		i < 0
		or i >= 25
		or buttons[i].disabled
		or absi(i % 5 - prev % 5) + absi(i / 5 - prev / 5) != 1
		or selected.size() >= 128
	):
		return
	selected.append(i)
	paint()


func undo() -> void:
	if selected.size() > 1:
		selected.pop_back()
		paint()


func paint() -> void:
	for i in buttons.size():
		var on := selected.has(i)
		buttons[i].add_theme_stylebox_override(
			"normal",
			UI.box(UI.GOLD if selected.back() == i else UI.MINT if on else UI.SURFACE, UI.BORDER, 5)
		)
		buttons[i].add_theme_color_override("font_color", UI.INK if on else UI.CREAM)
	status.text = "%d steps" % (selected.size() - 1)
	confirm.disabled = selected.back() != 24


func _unhandled_key_input(event: InputEvent) -> void:
	if not event.is_pressed() or not Nav.panel.is_empty():
		return
	var moves := {KEY_LEFT: -1, KEY_RIGHT: 1, KEY_UP: -5, KEY_DOWN: 5}
	if event.keycode in moves:
		step(int(selected.back()) + int(moves[event.keycode]))
	else:
		super(event)
