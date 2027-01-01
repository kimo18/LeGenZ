extends Control
var start: int
var args: PackedStringArray


func _process(_delta: float) -> void:
	queue_redraw()


func _draw() -> void:
	var elapsed := float(Time.get_ticks_msec() - start) / 1000.0
	var t := clampf((elapsed - 3.0) / 12.0, 0, 1)
	if not Settings.options.Motion:
		t = floor(t * 16) / 16.0
	for i in 7:
		var k := (i + int(args[3])) % 7
		var end := (i + int(args[4])) % 7
		var point := Vector2(
			lerpf(i + 1, end + 1, t) * size.x / 8,
			185 + sin(k * 1.3 + t * TAU * 2) * 105 * sin(t * PI)
		)
		point.x += cos(k + t * TAU * 2) * 64 * sin(t * PI)
		var on := elapsed < 3 and str(i + 1) in [args[1], args[2]]
		draw_circle(point, 32, UI.GOLD if on else UI.MUTED)
		if elapsed > 14.4:
			draw_string(
				ThemeDB.fallback_font,
				point + Vector2(-7, 8),
				str(end + 1),
				HORIZONTAL_ALIGNMENT_LEFT,
				-1,
				23,
				UI.INK
			)
