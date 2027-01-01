extends ChallengeInput
const Paper = preload("res://minigames/visuals/sketch_canvas.gd")
var canvas: Control
var remaining: Label


func controls() -> void:
	canvas = Paper.new()
	canvas.editable = true
	canvas.size_flags_vertical = SIZE_EXPAND_FILL
	canvas.custom_minimum_size.y = 226
	add_child(canvas)
	build_actions("Share drawing   ↵")
	remaining = UI.label(actions, "", 17, UI.MUTED, true)
	UI.button(actions, "Undo", canvas.undo, 100)
	UI.button(actions, "Clear", canvas.clear_drawing, 104)
	canvas.changed.connect(update)
	update()


func update() -> void:
	selected = canvas.strokes
	confirm.disabled = canvas.pen_down or selected.size() < 2
	remaining.text = (
		"Ink left   %d%%" % roundi(100.0 * (Paper.LIMIT - selected.size()) / Paper.LIMIT)
	)
