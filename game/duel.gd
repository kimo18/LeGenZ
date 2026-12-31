extends Control

const Round = preload("res://round.gd")
const ART = preload("res://art/mythic-ink.png")
const INK = Color("100e22")
const GOLD = Color("ffda88")
const IVORY = Color("fff4dd")
const BLUE = Color("6cebd9")
const RED = Color("ff887f")
const MUTED = Color("c9c5dc")
const LINE = Color("665776")
enum Phase { HOME, PLAY, REVEAL, RESULT }

var duel = Round.new()
var phase := Phase.HOME
var serif := SystemFont.new()
var sans := SystemFont.new()
var bold := SystemFont.new()
var option_buttons: Array[Button] = []
var action: Button

func _ready():
	serif.font_names = ["Georgia", "Noto Serif", "Times New Roman"]
	serif.font_weight = 700
	sans.font_names = ["Segoe UI", "Noto Sans", "Arial"]
	bold.font_names = sans.font_names
	bold.font_weight = 700
	home()

func clear_buttons():
	for node in get_children():
		remove_child(node)
		node.queue_free()
	option_buttons.clear()
	action = null
	queue_redraw()

func box(fill: Color, border: Color, radius := 6) -> StyleBoxFlat:
	var s = StyleBoxFlat.new()
	s.bg_color = fill
	s.border_color = border
	s.set_border_width_all(1)
	s.set_corner_radius_all(radius)
	return s

func button(area: Rect2, caption: String, callback: Callable, primary := false) -> Button:
	var b = Button.new()
	add_child(b)
	b.position = area.position
	b.size = area.size
	b.text = caption
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_override("font", bold)
	b.add_theme_font_size_override("font_size", 21 if primary else 19)
	for key in ["font_color", "font_hover_color", "font_pressed_color", "font_focus_color"]:
		b.add_theme_color_override(key, INK if primary else IVORY)
	b.add_theme_stylebox_override("normal", box(GOLD if primary else Color("27243c"), Color("ffe6b4") if primary else LINE))
	b.add_theme_stylebox_override("hover", box(IVORY if primary else Color("3b3451"), GOLD))
	b.add_theme_stylebox_override("pressed", box(Color("efb862") if primary else Color("534362"), GOLD))
	b.add_theme_stylebox_override("disabled", box(Color("252239"), Color("443d58")))
	b.add_theme_color_override("font_disabled_color", MUTED)
	var focus = box(Color.TRANSPARENT, Color.WHITE)
	focus.set_border_width_all(2)
	focus.expand_margin_top = 3
	focus.expand_margin_bottom = 3
	focus.expand_margin_left = 3
	focus.expand_margin_right = 3
	b.add_theme_stylebox_override("focus", focus)
	b.pressed.connect(callback)
	return b

func home():
	phase = Phase.HOME
	clear_buttons()
	action = button(Rect2(478, 442, 324, 62), "Start duel", start, true)

func start():
	duel.begin()
	ask()

func ask():
	phase = Phase.PLAY
	clear_buttons()
	for i in 4:
		var rect = Rect2(358 + 288*(i%2), 405 + 68*(i/2), 276, 58)
		var b = button(rect, "%d    %s" % [i+1, duel.choices[i]], select.bind(i))
		option_buttons.append(b)
	action = button(Rect2(358, 552, 564, 60), "Lock answer    [Enter]", confirm, true)
	action.disabled = true
	duel.start_clock(Time.get_ticks_msec())

func select(i: int):
	if phase != Phase.PLAY:
		return
	duel.selected = duel.choices[i]
	for k in 4:
		var b = option_buttons[k]
		b.text = "%s%d    %s" % [">  " if k == i else "", k+1, duel.choices[k]]
		var fill = Color("15434b") if k == i else Color("27243c")
		var edge = BLUE if k == i else LINE
		b.add_theme_stylebox_override("normal", box(fill, edge))
		b.add_theme_stylebox_override("hover", box(fill.lightened(0.12), edge))
	action.disabled = false
	action.grab_focus()

func confirm():
	if phase != Phase.PLAY or not duel.submit(Time.get_ticks_msec()):
		return
	phase = Phase.REVEAL
	action.hide()
	for i in 4:
		var b = option_buttons[i]
		b.text = "%d    %s" % [i+1, duel.choices[i]]
		b.disabled = true
		if duel.choices[i] == duel.flags[duel.index]:
			b.add_theme_stylebox_override("disabled", box(Color("15434b"), BLUE))
			b.add_theme_color_override("font_disabled_color", BLUE)
		elif duel.choices[i] == duel.selected:
			b.add_theme_stylebox_override("disabled", box(Color("552635"), RED))
			b.add_theme_color_override("font_disabled_color", RED)
	queue_redraw()
	await get_tree().create_timer(1.45).timeout
	if duel.advance():
		ask()
	else:
		result()

func result():
	phase = Phase.RESULT
	clear_buttons()
	var caption = "New match" if duel.hp.min() == 0 else "Next duel"
	action = button(Rect2(454, 468, 372, 60), caption, start, true)
	button(Rect2(454, 542, 372, 48), "Back to arena", home)

func _process(_delta):
	if phase == Phase.PLAY:
		if Time.get_ticks_msec() >= duel.deadline:
			confirm()
		queue_redraw()

func _input(event):
	if not event is InputEventKey or not event.pressed or event.echo:
		return
	var key = event.keycode
	if phase == Phase.PLAY and key >= KEY_1 and key <= KEY_4:
		select(key - KEY_1)
	elif key == KEY_ENTER or key == KEY_KP_ENTER:
		var focus = get_viewport().gui_get_focus_owner()
		if phase == Phase.REVEAL or (focus and focus != action):
			return
		if phase == Phase.PLAY:
			confirm()
		else:
			start()
	else:
		return
	get_viewport().set_input_as_handled()

func label(value: String, x: float, y: float, px: int, color := IVORY, face: Font = null):
	if face == null:
		face = bold
	var w = face.get_string_size(value, HORIZONTAL_ALIGNMENT_LEFT, -1, px).x
	var baseline = Vector2(round(x - w/2), round(y + (face.get_ascent(px) - face.get_descent(px))/2))
	draw_string(face, baseline + Vector2(0, 2), value, HORIZONTAL_ALIGNMENT_LEFT, -1, px, Color("090617b0"))
	draw_string(face, baseline, value, HORIZONTAL_ALIGNMENT_LEFT, -1, px, color)

func divider(y: float, half: float):
	for side in [-1, 1]:
		draw_line(Vector2(640 + side*12, y), Vector2(640 + side*half, y), GOLD, 1, true)
	draw_colored_polygon(PackedVector2Array([Vector2(634,y), Vector2(640,y-6), Vector2(646,y), Vector2(640,y+6)]), GOLD)

func _draw():
	draw_texture_rect(ART, Rect2(0, 0, 1280, 720), false)
	if phase == Phase.HOME:
		draw_home()
		return
	draw_rect(Rect2(0, 0, 1280, 720), Color("08041b42"))
	draw_rect(Rect2(0, 0, 1280, 108), Color("0e0b20f5"))
	draw_line(Vector2(0,108), Vector2(1280,108), Color("aa865e"), 2)
	for i in 2:
		draw_tower(i)
	label("LeGenZ", 640, 38, 34, GOLD, serif)
	label("MIDDLE BRIDGE", 640, 77, 15, MUTED)
	if phase == Phase.RESULT:
		draw_result()
	else:
		draw_question()

func draw_home():
	# A soft shadow behind the title keeps the central bridge visible.
	for i in 100:
		draw_rect(Rect2(275+i*1.7, 92+i, 730-i*3.4, 494-i*2), Color(0.025,0.01,0.09,0.012))
	label("LeGenZ", 640, 196, 96, IVORY, serif)
	divider(273, 167)
	label("World Explorer", 640, 329, 46, GOLD, serif)
	label("3 flags    /    8 seconds each    /    1 rival", 640, 389, 22)
	label("Win the duel to deal 300 tower damage.", 640, 536, 19)
	draw_rect(Rect2(0, 623, 1280, 97), Color("0e0b20ed"))
	draw_line(Vector2(0,623), Vector2(1280,623), Color("b08f66"), 1)
	label("MIDDLE BRIDGE", 640, 653, 17, GOLD)
	label("Pick with 1–4 or click   /   Press Enter to lock", 640, 679, 18, IVORY, sans)
	label("SCHOLAR", 125, 653, 17, BLUE)
	label("You", 125, 677, 16, IVORY, sans)
	label("RIVAL", 1155, 653, 17, RED)
	label("Practice bot", 1155, 677, 16, IVORY, sans)

func draw_tower(i: int):
	var x = 46 if i == 0 else 844
	var color = BLUE if i == 0 else RED
	label("YOU   /   MID" if i == 0 else "BOT   /   MID", x + 64, 35, 20, color)
	label("%d HP" % duel.hp[i], x + 341, 35, 20)
	for n in 10:
		var filled = n * Round.DAMAGE < duel.hp[i]
		draw_rect(Rect2(x + n*39, 61, 36, 15), color if filled else Color("413951"))

func panel(area: Rect2):
	var s = box(Color("110f24fa"), Color("d0a765"), 12)
	s.shadow_color = Color("09041a8c")
	s.shadow_size = 16
	draw_style_box(s, area)

func draw_question():
	panel(Rect2(322, 139, 636, 510))
	var seconds = clampf((duel.deadline - Time.get_ticks_msec()) / 1000.0, 0, 8)
	var color = GOLD if seconds > 3 else RED
	label("WORLD EXPLORER      /      FLAG %d OF 3" % (duel.index+1), 563, 179, 17, GOLD)
	if phase == Phase.PLAY:
		label("%d s" % ceili(seconds), 877, 179, 24, color)
	else:
		label("SEALED", 877, 179, 16, MUTED)
	draw_rect(Rect2(358, 207, 564, 4), Color("413951"))
	if phase == Phase.PLAY:
		draw_rect(Rect2(358, 207, 564*seconds/8, 4), color)
	label("Which country flies this flag?", 640, 247, 29, IVORY, serif)
	draw_flag(duel.flags[duel.index])
	if phase == Phase.REVEAL:
		var right = duel.selected == duel.flags[duel.index]
		var cue = "Correct" if right else ("Time’s up" if duel.selected.is_empty() else "Missed")
		label(cue + "   /   " + duel.flags[duel.index], 640, 566, 23, BLUE if right else RED)
		label("Bot chose " + duel.bot_choice, 640, 604, 19, MUTED)
	label("You   %d      —      %d   Bot" % duel.score, 640, 684, 22)

func draw_flag(country: String):
	var spec = Round.FLAGS[country]
	var size_px = Vector2(108 * spec[1], 108)
	var area = Rect2(Vector2(640, 331) - size_px/2, size_px)
	draw_rect(area.grow(2), Color("b8b3ce"))
	if spec[0] == "disc":
		draw_rect(area, Color(spec[2]))
		draw_circle(area.get_center(), 32.4, Color(spec[3]), true, -1, true)
		return
	var axis = 0 if spec[0] == "vertical" else 1
	area.size[axis] /= spec.size() - 2
	for i in range(2, spec.size()):
		draw_rect(area, Color(spec[i]))
		area.position[axis] += area.size[axis]

func draw_result():
	panel(Rect2(338, 161, 604, 470))
	var side = duel.damage_to
	var title = "Draw"
	var summary = "Both towers are safe."
	if side != -1:
		title = "Victory" if side == 1 else "Defeat"
		var tower = "Rival tower" if side == 1 else "Your tower"
		summary = tower + (" fell!" if duel.hp[side] == 0 else " lost 300 HP.")
	label("WORLD EXPLORER", 640, 214, 18, GOLD)
	label(title, 640, 275, 54, IVORY, serif)
	divider(326, 146)
	label("You   %d      —      %d   Bot" % duel.score, 640, 369, 30)
	label(summary, 640, 419, 22, GOLD)
