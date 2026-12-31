extends Control

const Round = preload("res://round.gd")
const STAGE = preload("res://art/arena.png")
const WIN = preload("res://art/win.png")
const LOSS = preload("res://art/loss.png")
const NAVY = Color("112950")
const INK = Color("102046")
const BLUE = Color("1656da")
const AQUA = Color("43f0db")
const ORANGE = Color("ff9555")
const GOLD = Color("ffdc37")
const WHITE = Color.WHITE
const FADE = Color("476285")
const PAPER = Color("f5fbff")
enum Phase { HOME, PLAY, REVEAL, RESULT }
var duel = Round.new()
var phase := Phase.HOME
var heavy := SystemFont.new()
var bold := SystemFont.new()
var option_buttons: Array[Button] = []
var action: Button

func _ready():
	heavy.font_names = ["Segoe UI Black", "Arial Black", "Segoe UI"]
	heavy.font_weight = 900
	bold.font_names = ["Segoe UI", "Arial"]
	bold.font_weight = 700
	home()

func clear_buttons():
	for node in get_children():
		remove_child(node)
		node.queue_free()
	option_buttons.clear()
	action = null
	queue_redraw()

# Native focusable controls provide mouse, keyboard and touch hit targets.
func button(area: Rect2, caption: String, callback: Callable) -> Button:
	var b = Button.new()
	b.flat = true
	b.position = area.position
	b.size = area.size
	b.accessibility_name = caption
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	for state in ["normal","hover","pressed","focus","disabled","hover_pressed"]:
		b.add_theme_stylebox_override(state, StyleBoxEmpty.new())
	for signal_event in [b.focus_entered,b.focus_exited,b.mouse_entered,b.mouse_exited,b.button_down,b.button_up]:
		signal_event.connect(queue_redraw)
	b.pressed.connect(callback)
	add_child(b)
	return b

func home():
	phase = Phase.HOME
	clear_buttons()
	action = button(Rect2(439,484,402,78), "Start duel", start)

func start():
	duel.begin()
	ask()

func ask():
	phase = Phase.PLAY
	clear_buttons()
	for i in 4:
		var rect = Rect2(375 + 273*(i%2), 404 + 81*(i/2), 257, 66)
		option_buttons.append(button(rect, duel.choices[i], select.bind(i)))
	action = button(Rect2(375,575,530,66), "Lock answer", confirm)
	action.disabled = true
	duel.start_clock(Time.get_ticks_msec())

func select(i: int):
	if phase != Phase.PLAY:
		return
	duel.selected = duel.choices[i]
	action.disabled = false
	action.grab_focus()
	queue_redraw()

func confirm():
	if phase != Phase.PLAY or not duel.submit(Time.get_ticks_msec()):
		return
	phase = Phase.REVEAL
	action.hide()
	for b in option_buttons:
		b.disabled = true
	queue_redraw()
	await get_tree().create_timer(1.45).timeout
	if duel.advance():
		ask()
	else:
		result()

func result():
	phase = Phase.RESULT
	clear_buttons()
	action = button(Rect2(434,493,412,72), "New match" if duel.hp.min() == 0 else "Next duel", start)
	button(Rect2(520,584,240,48), "Back to menu", home)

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

func pill(r: Rect2, color: Color, radius := 18, edge := Color.TRANSPARENT, width := 0):
	var box = StyleBoxFlat.new()
	box.bg_color = color
	box.set_corner_radius_all(radius)
	box.border_color = edge
	box.set_border_width_all(width)
	draw_style_box(box,r)

func text(s: String, x: float, y: float, px: int, c := INK, face: Font = null):
	if face == null:
		face = heavy
	var w = face.get_string_size(s,HORIZONTAL_ALIGNMENT_LEFT,-1,px).x
	var baseline = Vector2(round(x-w/2),round(y+(face.get_ascent(px)-face.get_descent(px))/2))
	draw_string(face,baseline,s,HORIZONTAL_ALIGNMENT_LEFT,-1,px,c)

func star(p: Vector2, radius: float, c: Color, rotation_offset := -PI/2):
	var points = PackedVector2Array()
	for i in 10:
		points.append(p + Vector2.from_angle(rotation_offset+i*PI/5)*radius*(1 if i%2 == 0 else 0.52))
	draw_colored_polygon(points,c)
	points.append(points[0])
	draw_polyline(points,c,1.2,true)

func logo(y: int, scale_factor: float):
	var m = Transform2D(-0.055,Vector2(640,y))
	m.x *= scale_factor
	m.y = (m.y - m.x.normalized()*0.18)*scale_factor
	draw_set_transform_matrix(m)
	var w = heavy.get_string_size("LeGenZ",HORIZONTAL_ALIGNMENT_LEFT,-1,126).x
	var start_pos = Vector2(-w/2,43)
	var last = heavy.get_string_size("LeGen",HORIZONTAL_ALIGNMENT_LEFT,-1,126).x
	for i in 3:
		var offset = [Vector2(0,11),Vector2.ZERO,Vector2.ZERO][i]
		draw_string_outline(heavy,start_pos+offset,"LeGenZ",HORIZONTAL_ALIGNMENT_LEFT,-1,126,[17,15,10][i],[Color("164789"),WHITE,INK][i])
	draw_string(heavy,start_pos,"LeGen",HORIZONTAL_ALIGNMENT_LEFT,-1,126,WHITE)
	draw_string(heavy,start_pos+Vector2(last,0),"Z",HORIZONTAL_ALIGNMENT_LEFT,-1,126,GOLD)
	star(Vector2(w/2+13,-59),36,INK,0.13)
	star(Vector2(w/2+13,-59),27,GOLD,0.13)
	draw_set_transform_matrix(Transform2D.IDENTITY)

func card(r: Rect2):
	pill(Rect2(r.position+Vector2(0,10),r.size),Color("17469aa0"),36)
	pill(Rect2(r.position+Vector2(0,6),r.size),Color("94caef"),36)
	pill(r,PAPER,36,WHITE,5)

func cta():
	var r = action.get_rect()
	var mid = r.get_center()
	var hover = action.is_hovered() or action.has_focus()
	if action.disabled:
		pill(r,Color("dfeaf6"),20)
		text("Pick an answer",mid.x,mid.y,23,FADE)
		return
	pill(r.grow(2),INK,23)
	r.size.y -= 6
	if action.button_pressed:
		r.position.y += 4
	pill(r,Color("f69713"),20)
	r.size.y -= 5
	pill(r,Color("ffeb5d") if hover else GOLD,19)
	pill(Rect2(r.position+Vector2(13,4),Vector2(r.size.x-26,4)),Color("fff383"),2)
	text(action.accessibility_name,mid.x-34,r.get_center().y,27,INK)
	var key = Vector2(mid.x+96,r.get_center().y+2)
	pill(Rect2(key.x-31,key.y-14,62,28),Color("ffe983"),8,Color("b88710"),2)
	text("Enter",key.x,key.y-1,16,INK,bold)

func _draw():
	var image = STAGE
	if phase == Phase.RESULT:
		if duel.damage_to == 1: image = WIN
		if duel.damage_to == 0: image = LOSS
	draw_texture_rect(image,Rect2(0,0,1280,720),false)
	if phase == Phase.HOME:
		draw_home()
		return
	logo(64,0.49)
	for i in 2:
		tower(i)
	if phase == Phase.RESULT:
		draw_result()
	else:
		score_badge(0)
		score_badge(1)
		draw_question()

func draw_home():
	logo(177,1.16)
	card(Rect2(392,295,496,303))
	pill(Rect2(535,272,210,47),NAVY,24,WHITE,3)
	text("PRACTICE DUEL",640,295,19,WHITE)
	text("World Explorer",640,360,46)
	text("Name 3 flags. You have 8 seconds each.",640,417,22,NAVY,bold)
	text("Beat the bot to deal 300 tower damage.",640,449,21,FADE,bold)
	cta()
	for i in 2:
		var x = 164 if i == 0 else 1116
		pill(Rect2(x-88,620,176,56),NAVY,28,WHITE,3)
		text("YOU" if i == 0 else "BOT",x,647,25,AQUA if i == 0 else ORANGE)

func tower(i: int):
	var x = 32 if i == 0 else 884
	var col = AQUA if i == 0 else ORANGE
	pill(Rect2(x,25,364,84),Color("1c568699"),23)
	pill(Rect2(x,20,364,84),NAVY,23,WHITE,3)
	# Crenellated tower silhouette.
	var base = Vector2(x+28,43)
	for j in 3:
		draw_rect(Rect2(base+Vector2(j*12,0),Vector2(8,12)),col)
	draw_rect(Rect2(base+Vector2(0,9),Vector2(32,7)),col)
	draw_rect(Rect2(base+Vector2(4,15),Vector2(24,21)),col)
	draw_rect(Rect2(base+Vector2(0,34),Vector2(32,5)),col)
	pill(Rect2(base+Vector2(12,24),Vector2(8,18)),NAVY,4)
	text("Your tower" if i==0 else "Bot tower",x+139,48,21,WHITE)
	text("%d HP" % duel.hp[i],x+291,48,21,col)
	for j in 10:
		var filled = j * Round.DAMAGE < duel.hp[i]
		pill(Rect2(x+79+26*j,73,23,10),col if filled else Color("445877"),3)

func score_badge(i: int):
	var x = 167 if i == 0 else 1113
	var col = AQUA if i == 0 else ORANGE
	pill(Rect2(x-90,613,180,67),NAVY,34,WHITE,3)
	text("YOU" if i==0 else "BOT",x-28,645,23,WHITE)
	draw_circle(Vector2(x+52,646),25,col,true,-1,true)
	text(str(duel.score[i]),x+52,644,28)

func draw_question():
	card(Rect2(347,126,586,545))
	text("FLAG %d OF 3" % (duel.index+1),439,173,21,BLUE)
	var left = clampf((duel.deadline-Time.get_ticks_msec()) / 1000.0,0,8)
	var accent = BLUE if left > 3 else Color("d93746")
	pill(Rect2(533,168,274,13),Color("dce7f6"),7)
	if phase == Phase.PLAY:
		pill(Rect2(533,168,274*left/8,13),accent,7)
		pill(Rect2(823,150,82,48),NAVY if left>3 else accent,24)
		var p = Vector2(844,174)
		draw_arc(p,9,0,TAU,28,WHITE,2.5,true)
		draw_line(p,p+Vector2(0,-6),WHITE,2.5,true)
		draw_line(p,p+Vector2(4,2),WHITE,2.5,true)
		text("%ds" % ceili(left),876,173,22,WHITE)
	else:
		text("Done",864,173,21,FADE)
	text("Which country is this?",640,229,37)
	draw_flag(duel.flags[duel.index])
	for i in 4:
		answer_tile(i)
	if phase == Phase.REVEAL:
		var correct = duel.selected == duel.flags[duel.index]
		var word = "Correct!" if correct else ("Time’s up!" if duel.selected.is_empty() else "Missed!")
		text(word+"   "+duel.flags[duel.index],640,586,25,Color("007555") if correct else Color("b63140"))
		text("Bot chose "+duel.bot_choice,640,625,20,FADE,bold)
	else:
		cta()

func answer_tile(i: int):
	var b = option_buttons[i]
	var r = b.get_rect()
	var name_text = duel.choices[i]
	var picked = name_text == duel.selected
	var right = name_text == duel.flags[duel.index]
	var outline = Color("b4cce6")
	var fill = WHITE
	var badge = Color("dfedfd")
	var fg = NAVY
	var mark = str(i+1)
	if phase == Phase.PLAY:
		if b.is_hovered() or b.has_focus(): outline = BLUE
		if picked:
			fill = BLUE
			outline = Color("092f95")
			badge = WHITE
			fg = WHITE
	elif right or picked:
		fill = Color("ccf9e5") if right else Color("ffe3da")
		outline = Color("078859") if right else Color("d04135")
		mark = "✓" if right else "×"
		badge = WHITE
	pill(Rect2(r.position+Vector2(0,4),r.size),outline,19)
	pill(r,fill,19,outline,3)
	var p = r.position+Vector2(33,33)
	pill(Rect2(p-Vector2(18,18),Vector2(36,36)),badge,11)
	text(mark,p.x,p.y-1,21,NAVY,bold)
	text(name_text,r.get_center().x+19,r.get_center().y-1,23,fg)

func draw_flag(country: String):
	var spec = Round.FLAGS[country]
	var flag_size = Vector2(112*spec[1],112)
	var area = Rect2(Vector2(640,326)-flag_size/2,flag_size)
	pill(area.grow(5),Color("c3d6e9"),5)
	pill(area.grow(3),WHITE,4)
	if spec[0] == "disc":
		draw_rect(area,Color(spec[2]))
		draw_circle(area.get_center(),33.6,Color(spec[3]),true,-1,true)
		return
	var axis = 0 if spec[0] == "vertical" else 1
	area.size[axis] /= spec.size()-2
	for i in range(2,spec.size()):
		draw_rect(area,Color(spec[i]))
		area.position[axis] += area.size[axis]

func draw_result():
	var side = duel.damage_to
	var title = "It's a draw!" if side == -1 else ("You win!" if side == 1 else "Bot wins!")
	card(Rect2(384,156,512,495))
	pill(Rect2(522,133,236,47),NAVY,24,WHITE,3)
	text("WORLD EXPLORER",640,155,19,WHITE)
	text(title,640,228,56)
	star(Vector2(453,233),22,GOLD)
	star(Vector2(827,233),22,GOLD)
	pill(Rect2(434,287,412,107),NAVY,26)
	text("YOU",491,339,23,AQUA)
	text("BOT",789,339,23,ORANGE)
	text(str(duel.score[0]),587,336,64,WHITE)
	text(str(duel.score[1]),693,336,64,WHITE)
	pill(Rect2(629,336,22,8),WHITE,4)
	var line = "Both towers are safe."
	if side != -1:
		line = ("Bot tower" if side == 1 else "Your tower") + (" fell!" if duel.hp[side] == 0 else " lost 300 HP.")
	text(line,640,441,28)
	cta()
	var back = get_child(1)
	text("Back to menu",640,606,21,BLUE if back.is_hovered() or back.has_focus() else FADE,bold)
