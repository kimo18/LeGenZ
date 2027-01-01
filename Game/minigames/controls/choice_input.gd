extends ChallengeInput
var buttons: Array[Button] = []
var summary: Label


func controls() -> void:
	var n := int(card.Columns)
	if n <= 0:
		n = 1 if card.Options.size() < 4 else 2
	var g := UI.grid(self, n, 3 if n >= 5 else 9)
	if n < 8:
		g.size_flags_vertical = SIZE_EXPAND_FILL
	var large: bool = card.Art == "" and n <= 2 and card.Options.size() <= 4
	for i in card.Options.size():
		var title: String = card.Options[i]
		if n < 3 and not title.is_empty():
			title = "%d    %s" % [i + 1, title]
		var b := UI.button(
			g,
			title,
			choose.bind(i),
			0,
			false,
			48 if n >= 5 else 58,
			22 if large else 16 if n >= 4 else 19
		)
		b.disabled = title.is_empty()
		b.focus_mode = Control.FOCUS_NONE
		b.size_flags_vertical = SIZE_EXPAND_FILL
		buttons.append(b)
	if not card.Instant:
		build_actions("Lock choice    ↵")
		confirm.disabled = true
		if card.Count > 1:
			summary = UI.label(actions, "", 19, UI.MINT, true)
			UI.button(actions, "Undo", undo, 112)
			update_choices()


func undo() -> void:
	if not selected.is_empty():
		selected.pop_back()
		update_choices()


func choose(index: int) -> void:
	if pending or index < 0 or index >= buttons.size() or buttons[index].disabled:
		return
	if int(card.Count) == 1:
		selected = [index]
	elif card.Kind != "sequence" and selected.has(index):
		selected.erase(index)
	elif selected.size() < int(card.Count):
		selected.append(index)
	if card.Instant:
		commit()
	else:
		update_choices()


func update_choices() -> void:
	for i in buttons.size():
		var on := selected.has(i)
		buttons[i].add_theme_stylebox_override(
			"normal", UI.box(UI.MINT if on else UI.SURFACE, UI.MINT if on else UI.BORDER, 5, 7)
		)
		buttons[i].add_theme_color_override("font_color", UI.INK if on else UI.CREAM)
	confirm.disabled = selected.size() != int(card.Count)
	if summary != null:
		var values := PackedStringArray()
		for i in selected:
			values.append(card.Options[i])
		summary.text = "%d/%d   " % [selected.size(), card.Count] + "  →  ".join(values)
		summary.tooltip_text = summary.text


func _unhandled_key_input(event: InputEvent) -> void:
	if not event.is_pressed() or event.is_echo() or not Nav.panel.is_empty():
		return
	if event.keycode >= KEY_1 and event.keycode <= KEY_9:
		choose(event.keycode - KEY_1)
	elif event.keycode == KEY_SPACE and buttons.size() == 1:
		choose(0)
	elif event.keycode == KEY_BACKSPACE:
		undo()
	else:
		super(event)
