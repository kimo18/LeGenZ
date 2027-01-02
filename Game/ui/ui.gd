class_name UI
extends RefCounted
const Fonts = preload("res://ui/game_fonts.gd")
const INK := Color("0c0d19")
const PANEL := Color("151729f7")
const SURFACE := Color("23253b")
const BORDER := Color("45465c")
const CREAM := Color("fff0d6")
const MUTED := Color("b1b6d1")
const GOLD := Color("ffd178")
const MINT := Color("5bf3d2")
const RED := Color("ff847f")


static func box(fill: Color, edge := BORDER, padding := 16, radius := 10) -> StyleBoxFlat:
	var s := StyleBoxFlat.new()
	s.bg_color = fill
	s.border_color = edge
	s.set_border_width_all(1)
	s.set_corner_radius_all(radius)
	s.set_content_margin_all(padding)
	return s


static func fill(node: Control, parent: Node) -> void:
	parent.add_child(node)
	node.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)


static func place(node: Control, parent: Node, x: float, y: float, w: float, h: float) -> void:
	parent.add_child(node)
	node.position = Vector2(x, y)
	node.size = Vector2(w, h)


static func clear(parent: Node) -> void:
	for child in parent.get_children():
		parent.remove_child(child)
		child.queue_free()


static func back(parent: Node, art: String, shade := 0.4) -> void:
	var image := TextureRect.new()
	image.texture = load("res://art/" + art + ".png")
	image.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	image.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	image.mouse_filter = Control.MOUSE_FILTER_IGNORE
	fill(image, parent)
	veil(parent, shade)


static func veil(parent: Node, opacity: float) -> void:
	var rect := ColorRect.new()
	rect.color = Color(0.025, 0.025, 0.07, opacity)
	fill(rect, parent)


static func panel(
	parent: Node, x: float, y: float, w: float, h: float, edge := BORDER, pad := 22, bg := PANEL
) -> VBoxContainer:
	var panel_node := PanelContainer.new()
	panel_node.add_theme_stylebox_override("panel", box(bg, edge, pad, 14))
	place(panel_node, parent, x, y, w, h)
	return col(panel_node, 12)


static func modal(parent: Control, title: String, w := 900, h := 700) -> VBoxContainer:
	veil(parent, 0.82)
	var body := panel(parent, (1440 - w) / 2.0, (900 - h) / 2.0, w, h, GOLD, 24, INK)
	var bar := row(body)
	label(bar, title, 32, CREAM, true, true)
	button(bar, "Close", Nav.dismiss, 116)
	rule(body)
	return body


static func col(parent: Node, gap := 10) -> VBoxContainer:
	var v := VBoxContainer.new()
	v.add_theme_constant_override("separation", gap)
	parent.add_child(v)
	return v


static func row(parent: Node, gap := 10) -> HBoxContainer:
	var h := HBoxContainer.new()
	h.add_theme_constant_override("separation", gap)
	parent.add_child(h)
	return h


static func grid(parent: Node, columns: int, gap := 10) -> GridContainer:
	var g := GridContainer.new()
	g.columns = columns
	g.add_theme_constant_override("h_separation", gap)
	g.add_theme_constant_override("v_separation", gap)
	parent.add_child(g)
	return g


static func scroll(parent: Node, minimum := 0) -> VBoxContainer:
	var sc := ScrollContainer.new()
	sc.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	sc.size_flags_vertical = Control.SIZE_EXPAND_FILL
	sc.custom_minimum_size.y = minimum
	parent.add_child(sc)
	var content := col(sc)
	content.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	return content


static func expand(node: Control) -> void:
	node.size_flags_horizontal = Control.SIZE_EXPAND_FILL


static func space(parent: Node) -> void:
	var node := Control.new()
	node.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	node.size_flags_vertical = Control.SIZE_EXPAND_FILL
	node.mouse_filter = Control.MOUSE_FILTER_IGNORE
	parent.add_child(node)


static func rule(parent: Node) -> void:
	var line := ColorRect.new()
	line.custom_minimum_size.y = 1
	line.color = BORDER
	parent.add_child(line)


static func label(
	parent: Node, value: String, px := 22, color := CREAM, stretch := false, serif := false
) -> Label:
	var l := Label.new()
	l.text = value
	l.add_theme_color_override("font_color", color)
	l.add_theme_font_size_override(
		"font_size", px + (2 if Settings.options.Large and px < 29 else 0)
	)
	l.add_theme_font_override("font", Fonts.HEADING if serif else Fonts.body())
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	if stretch:
		expand(l)
		l.clip_text = true
	parent.add_child(l)
	return l


static func copy(parent: Node, value: String, px := 21, color := MUTED) -> Label:
	var l := label(parent, value, px, color)
	l.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	return l


static func button(
	parent: Node,
	title: String,
	callback: Callable,
	width := 0,
	primary := false,
	height := 54,
	px := 20
) -> Button:
	var b := Button.new()
	b.add_theme_font_override("font", Fonts.body())
	b.text = title
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.custom_minimum_size = Vector2(width, height)
	if width == 0:
		expand(b)
	b.clip_text = true
	b.tooltip_text = title
	b.add_theme_font_size_override("font_size", px + (2 if Settings.options.Large else 0))
	b.add_theme_stylebox_override(
		"normal", box(GOLD if primary else SURFACE, GOLD if primary else BORDER, 7, 8)
	)
	b.add_theme_stylebox_override(
		"hover", box(Color("ffdfa0") if primary else Color("343950"), MINT, 7, 8)
	)
	b.add_theme_stylebox_override("pressed", box(MINT, MINT, 7, 8))
	b.add_theme_stylebox_override("disabled", box(Color("161829"), BORDER, 7, 8))
	b.add_theme_stylebox_override("focus", box(Color.TRANSPARENT, MINT, 0, 8))
	b.add_theme_color_override("font_color", INK if primary else CREAM)
	b.add_theme_color_override("font_hover_color", INK if primary else MINT)
	b.add_theme_color_override("font_pressed_color", INK)
	b.add_theme_color_override("font_disabled_color", MUTED)
	b.pressed.connect(callback)
	parent.add_child(b)
	return b


static func field(parent: Node, placeholder: String, value := "", limit := 80) -> LineEdit:
	var edit := LineEdit.new()
	edit.add_theme_font_override("font", Fonts.body())
	edit.text = value
	edit.placeholder_text = placeholder
	edit.max_length = limit
	edit.custom_minimum_size.y = 56
	expand(edit)
	edit.add_theme_stylebox_override("normal", box(INK, BORDER, 12))
	edit.add_theme_stylebox_override("focus", box(INK, MINT, 12))
	edit.add_theme_font_size_override("font_size", 22)
	edit.add_theme_color_override("font_color", CREAM)
	parent.add_child(edit)
	return edit


static func texture(parent: Node, asset: Texture2D, w: int, h: int) -> TextureRect:
	var node := TextureRect.new()
	node.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	node.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	node.texture = asset
	node.custom_minimum_size = Vector2(w, h)
	node.mouse_filter = Control.MOUSE_FILTER_IGNORE
	parent.add_child(node)
	return node


static func slot(parent: Node, role: int, hero := 0, side := 64) -> TextureRect:
	return texture(parent, AtlasImages.portrait(role, hero), side, side)


static func clock(seconds: float) -> String:
	return "%02d:%02d" % [int(seconds) / 60, int(seconds) % 60]


static func header(parent: Node, section: String) -> HBoxContainer:
	var bar := PanelContainer.new()
	bar.add_theme_stylebox_override("panel", box(INK, BORDER, 12, 0))
	place(bar, parent, 0, 0, 1440, 86)
	var h := row(bar, 18)
	texture(h, load("res://art/crest.svg"), 54, 54)
	label(h, "LeGenZ", 32, CREAM, false, true)
	label(h, "   /   " + section.to_upper(), 18, MINT, true)
	return h


static func send(action: String, value := 0, target := 0) -> Callable:
	return func(): Live.send(action, value, target)
