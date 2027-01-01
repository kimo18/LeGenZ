extends Label


func present(bar: ProgressBar, delta: int) -> void:
	bar.add_child(self)
	mouse_filter = MOUSE_FILTER_IGNORE
	z_index = 2
	horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	add_theme_font_size_override("font_size", 16)
	add_theme_color_override("font_color", UI.MINT if delta > 0 else UI.GOLD)
	add_theme_stylebox_override("normal", UI.box(UI.INK, UI.BORDER, 2, 6))
	size = Vector2(100, 24)
	position = Vector2((bar.size.x - 100) * 0.5, bar.size.y + 1)
	text = "%+d HP" % delta
	var tween := create_tween()
	if Settings.options.Motion:
		(
			tween
			. tween_property(self, "position:y", position.y + 6, 0.22)
			. set_trans(Tween.TRANS_QUAD)
			. set_ease(Tween.EASE_OUT)
		)
	tween.tween_interval(1.45)
	if Settings.options.Motion:
		tween.tween_property(self, "modulate:a", 0.0, 0.24)
	tween.tween_callback(queue_free)
