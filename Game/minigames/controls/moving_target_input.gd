extends ChallengeInput
var field: Control
var targets: Array[Button] = []
var base_time := 0


func controls() -> void:
	field = Control.new()
	field.custom_minimum_size.y = 310
	field.size_flags_vertical = SIZE_EXPAND_FILL
	field.clip_contents = true
	add_child(field)
	base_time = Time.get_ticks_msec() - int(Session.state.Age)
	for i in 5:
		var b := UI.button(field, card.Options[i], hit.bind(i), 104, false, 94, 32)
		b.size = Vector2(104, 94)
		b.focus_mode = FOCUS_NONE
		targets.append(b)


func hit(index: int) -> void:
	if pending or not Nav.panel.is_empty():
		return
	selected = [index]
	commit()


func _process(_delta: float) -> void:
	var t: float = (Time.get_ticks_msec() - base_time) / 1000.0
	if not Settings.options.Motion:
		t = floor(t * 1.4) / 1.4
	for i in targets.size():
		var b := targets[i]
		var slot := field.size.x / 5.0
		b.position.x = slot * (i + 0.5) - b.size.x / 2 + sin(t * 1.8 + i) * 26
		b.position.y = (field.size.y - b.size.y) * (0.5 + 0.43 * sin(1.4 * t + 1.256 * i))
