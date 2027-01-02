extends Control


func _ready() -> void:
	preload("res://hall/hall_navigation.gd").build(self, false)
	var hero := TextureRect.new()
	hero.texture = load("res://art/hall.png")
	hero.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	hero.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	UI.place(hero, self, 336, 102, 1104, 570)
	var shade := GradientTexture2D.new()
	shade.gradient = Gradient.new()
	shade.gradient.offsets = PackedFloat32Array([0.0, 0.32, 0.61])
	shade.gradient.colors = PackedColorArray([UI.INK, Color("0c0d19da"), Color("0c0d1900")])
	var fade := TextureRect.new()
	fade.texture = shade
	fade.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	UI.place(fade, self, 336, 102, 1104, 570)
	var intro := VBoxContainer.new()
	intro.add_theme_constant_override("separation", 13)
	UI.place(intro, self, 380, 178, 410, 413)
	UI.label(intro, "5V5    /    GAME OVERVIEW", 17, UI.MINT)
	UI.label(intro, "Five friends.", 52, UI.CREAM, false, true)
	UI.label(intro, "One Core.", 52, UI.GOLD, false, true)
	UI.copy(intro, "Win mini-game duels to damage towers. Open a bridge and strike the enemy Core before they break yours.", 21, UI.CREAM)
	UI.space(intro)
	var buttons := UI.row(intro)
	UI.button(buttons, "How to play", Nav.show.bind("map"), 174, true, 56, 19)
	UI.button(buttons, "Mini-games", Nav.show.bind("book"), 168, false, 56, 19)
	var strip := UI.panel(self, 336, 672, 1104, 228, UI.BORDER, 20, UI.INK)
	var labels := UI.row(strip)
	UI.label(labels, "FIVE ROLES   /   ONE TEAM", 17, UI.MINT, true)
	UI.button(labels, "Explore champions   →", Nav.show.bind("champions"), 252, false, 42, 17)
	var row := UI.row(strip, 14)
	for i in 5:
		var card := UI.col(row, 4)
		UI.expand(card)
		var role := UI.row(card, 8)
		UI.slot(role, i, 0, 86)
		var name_box := UI.col(role, 4)
		UI.expand(name_box)
		UI.label(name_box, Session.catalog.Roles[i], 17, UI.GOLD, true)
		UI.label(name_box, ["Memory", "Logic", "Trivia", "Speed", "Bluff"][i], 15, UI.MUTED, true)
