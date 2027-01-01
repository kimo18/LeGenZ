extends Control
var description: PackedStringArray


func _draw() -> void:
	var frame := Rect2(size.x / 2 - 110, 5, 220, 140)
	draw_rect(frame.grow(3), UI.GOLD, false, 2)
	if description[0] == "circle":
		draw_rect(frame, Color(description[1]))
		draw_circle(
			frame.position + Vector2(frame.size.x * float(description[3]) / 100, 70),
			42,
			Color(description[2]),
			true,
			-1,
			true
		)
		return
	var n := description.size() - 1
	var vertical := description[0] == "vertical"
	for i in n:
		var segment := frame
		if vertical:
			segment.size.x /= n
			segment.position.x += segment.size.x * i
			segment.size.x += 1
		else:
			segment.size.y /= n
			segment.position.y += segment.size.y * i
			segment.size.y += 1
		draw_rect(segment, Color(description[i + 1]))
