extends Control

signal changed
const LIMIT := 128
var strokes: Array = []
var editable := false
var pen_down := false
var finger := -1


func _ready() -> void:
	mouse_filter = MOUSE_FILTER_STOP if editable else MOUSE_FILTER_IGNORE
	mouse_default_cursor_shape = CURSOR_CROSS if editable else CURSOR_ARROW


func paper() -> Rect2:
	var w := minf(size.x, size.y * 2.65)
	var h := w / 2.65
	return Rect2((size - Vector2(w, h)) * 0.5, Vector2(w, h))


func _draw() -> void:
	var page := paper()
	draw_rect(page, UI.CREAM)
	var prior := Vector2.ZERO
	var first := true
	for raw in strokes:
		var v := int(raw)
		if v < 0:
			first = true
			continue
		var xy := Vector2(v >> 8, v & 255) / 255.0
		var pt := page.position + xy * page.size
		if not first:
			draw_line(prior, pt, UI.INK, 5.0, true)
		draw_circle(pt, 2.5, UI.INK)
		prior = pt
		first = false


func _gui_input(event: InputEvent) -> void:
	if not editable:
		return
	if event is InputEventScreenTouch:
		if event.pressed and finger < 0:
			finger = event.index
			begin(event.position)
		elif not event.pressed and event.index == finger:
			finish()
			finger = -1
	elif event is InputEventScreenDrag and event.index == finger:
		add_point(event.position)
	elif finger < 0 and event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		if event.pressed:
			begin(event.position)
		else:
			finish()
	elif finger < 0 and event is InputEventMouseMotion and pen_down:
		if event.button_mask & MOUSE_BUTTON_MASK_LEFT:
			add_point(event.position)
		else:
			finish()


func begin(pos: Vector2) -> void:
	if not paper().has_point(pos) or strokes.size() > LIMIT - 3:
		return
	if not strokes.is_empty():
		strokes.append(-1)
	pen_down = true
	add_point(pos)


func add_point(pos: Vector2) -> void:
	if not pen_down or strokes.size() >= LIMIT:
		return
	var page := paper()
	var unit := ((pos - page.position) / page.size).clamp(Vector2.ZERO, Vector2.ONE)
	var coords := Vector2i((unit * 255).round())
	if not strokes.is_empty() and int(strokes.back()) >= 0:
		var last := int(strokes.back())
		var old := Vector2(last >> 8, last & 255) / 255.0
		if ((unit - old) * page.size).length() < maxf(page.size.x / 105.0, 3.0):
			return
	strokes.append((coords.x << 8) | coords.y)
	changed.emit()
	queue_redraw()


func finish() -> void:
	if not pen_down:
		return
	pen_down = false
	if strokes.size() == 1 or (strokes.size() >= 2 and int(strokes[-2]) == -1):
		undo()
	changed.emit()


func undo() -> void:
	pen_down = false
	while not strokes.is_empty() and int(strokes.pop_back()) != -1:
		pass
	changed.emit()
	queue_redraw()


func clear_drawing() -> void:
	strokes.clear()
	pen_down = false
	changed.emit()
	queue_redraw()
