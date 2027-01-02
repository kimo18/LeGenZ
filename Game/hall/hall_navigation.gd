extends RefCounted


static func build(screen: Control, playing: bool) -> void:
	UI.back(screen, "temple", 0.83)
	screen.add_child(preload("res://social/social_rail.gd").new())
	var nav := UI.row(UI.panel(screen, 336, 0, 1104, 102, UI.BORDER, 19, UI.INK), 14)
	UI.button(nav, "Play    →", open_play, 172, true, 60, 24)
	UI.button(nav, "Home", Nav.go.bind("hall"), 128, false, 60, 20).add_theme_color_override("font_color", UI.CREAM if playing else UI.MINT)
	UI.button(nav, "Profile", Nav.show.bind("profile"), 128, false, 60, 20)
	UI.space(nav)
	if not Settings.pending_code.is_empty() and not Party.searching():
		UI.button(nav, "Rejoin room", Nav.go.bind("reconnect"), 168, false, 60, 18)
	var shop := UI.button(nav, "", Nav.show.bind("relics"), 64, false, 60)
	shop.icon = load("res://art/hall_shop.svg")
	shop.icon_alignment = HORIZONTAL_ALIGNMENT_CENTER
	shop.tooltip_text = "Relic shop • View items and prices"
	UI.texture(nav, load("res://art/crest.svg"), 54, 54)
	UI.label(nav, "LeGenZ", 34, UI.GOLD, false, true)


static func open_play() -> void:
	Session.chosen_mode = "Ranked"
	Nav.go("setup")
