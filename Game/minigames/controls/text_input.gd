extends ChallengeInput
var field: LineEdit


func controls() -> void:
	UI.space(self)
	field = UI.field(self, "Type your answer", "", 250)
	if card.Kind == "number":
		field.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_NUMBER
	if Session.state.Game == 33:
		field.shortcut_keys_enabled = false
		field.context_menu_enabled = false
		field.middle_mouse_paste_enabled = false
	field.text_submitted.connect(func(_msg): commit())
	field.grab_focus()
	UI.space(self)
	build_actions("Seal answer    ↵")


func commit() -> void:
	if pending or not Nav.panel.is_empty() or field.text.strip_edges().is_empty():
		return
	if card.Kind == "number" and not field.text.is_valid_int():
		Session.problem.emit("Enter a whole number.")
		return
	pending = true
	submitted.emit([], field.text.strip_edges())
