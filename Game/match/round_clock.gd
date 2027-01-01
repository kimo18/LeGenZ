extends Control
var seconds := 0
var total := 1
var caption: Label
var last_key := ""
var alert := false


func _ready() -> void:
	mouse_filter = MOUSE_FILTER_IGNORE
	custom_minimum_size = Vector2(114, 108)
	caption = UI.label(self, "", 36, UI.MINT)
	caption.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	caption.set_anchors_and_offsets_preset(PRESET_FULL_RECT)


func _process(_delta: float) -> void:
	var s := Session.state
	if not s.has("Time"):
		return
	var remaining := Session.remaining("Time" if s.Card != null else "Left")
	var key: String = str(s.Phase) + s.Question
	if key != last_key:
		last_key = key
		total = maxi(1, ceili(remaining))
		alert = false
	seconds = ceili(remaining)
	caption.text = "Ⅱ" if s.Paused else str(seconds)
	caption.add_theme_color_override("font_color", color_for_time())
	if (
		total > 5
		and seconds <= 5
		and seconds > 0
		and not alert
		and s.CanAct
		and s.Card != null
		and not s.Paused
	):
		alert = true
		MatchAudio.five_seconds()
		if Settings.options.Vibrate and OS.has_feature("mobile"):
			Input.vibrate_handheld(65)
	queue_redraw()


func color_for_time() -> Color:
	return UI.RED if seconds <= 5 else UI.GOLD if seconds <= 10 else UI.MINT


func _draw() -> void:
	var center := size / 2
	draw_circle(center, 49, UI.INK)
	draw_arc(center, 48, 0, TAU, 80, UI.BORDER, 5, true)
	draw_arc(
		center,
		48,
		-PI / 2,
		-PI / 2 + TAU * minf(float(seconds) / maxi(total, 1), 1.0),
		80,
		color_for_time(),
		5,
		true
	)
	draw_arc(center, 41, 0, TAU, 72, UI.GOLD, 1, true)
