class_name ChallengeInput
extends VBoxContainer
signal submitted(picks: Array, text: String)
@export_multiline var instructions: String
var card: Dictionary
var pending := false
var confirm: Button
var selected: Array = []
var actions: HBoxContainer


func build(data: Dictionary) -> void:
	card = data
	add_theme_constant_override("separation", 10)
	if not instructions.is_empty() and int(card.Columns) < 8:
		UI.copy(self, instructions, 17, UI.MUTED)
	UI.copy(
		self, card.Prompt, 23 if card.Prompt.length() > 62 or card.Columns >= 8 else 30, UI.CREAM
	)
	if card.Art != "":
		preload("res://minigames/visuals/visual_prompt.gd").render(self, card.Art)
	if card.has("Drawing"):
		var paper := preload("res://minigames/visuals/sketch_canvas.gd").new()
		paper.strokes = card.Drawing
		paper.custom_minimum_size.y = 196
		add_child(paper)
	controls()


func controls() -> void:
	pass


func build_actions(title: String) -> void:
	actions = UI.row(self)
	confirm = UI.button(actions, title, commit, 0, true, 56, 21)


func commit() -> void:
	if pending or not Nav.panel.is_empty() or (confirm != null and confirm.disabled):
		return
	pending = true
	submitted.emit(selected, "")


func enable_retry() -> void:
	pending = false


func _unhandled_key_input(event: InputEvent) -> void:
	if not event.is_pressed() or event.is_echo() or not Nav.panel.is_empty():
		return
	if event.keycode in [KEY_ENTER, KEY_KP_ENTER] and confirm != null:
		commit()
		get_viewport().set_input_as_handled()
