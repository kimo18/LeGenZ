extends ChallengeInput
var cell := 0


func controls() -> void:
	cell = int(card.Budget)
	var grid := UI.grid(self, 5, 4)
	for i in 25:
		var title: String = "You" if cell == i else "Gate" if i == 24 else str(i + 1)
		var b := UI.button(grid, title, step.bind(i), 0, cell == i, 56, 19)
		b.disabled = cell != i and absi(i % 5 - cell % 5) + absi(i / 5 - cell / 5) != 1
	UI.label(self, "Tap an adjacent square or use the arrow keys.", 17, UI.MUTED)


func step(i: int) -> void:
	if i < 0 or i >= 25 or absi(i % 5 - cell % 5) + absi(i / 5 - cell / 5) != 1:
		return
	selected = [i]
	commit()


func _unhandled_key_input(event: InputEvent) -> void:
	if not event.is_pressed() or not Nav.panel.is_empty():
		return
	var moves := {KEY_LEFT: -1, KEY_RIGHT: 1, KEY_UP: -5, KEY_DOWN: 5}
	if event.keycode in moves:
		step(cell + int(moves[event.keycode]))
