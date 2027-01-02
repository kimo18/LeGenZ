extends Control


func _ready() -> void:
	UI.back(self, "temple", 0.15)
	var h := UI.header(self, "The Hall")
	UI.button(h, "Champions", Nav.show.bind("champions"), 158)
	UI.button(h, "Relics", Nav.show.bind("relics"), 110)
	UI.button(h, "Settings", Nav.show.bind("settings"), 142)
	UI.button(h, "Sign in" if OS.has_feature("web") else "Change host", Nav.go.bind("welcome"), 165)
	var body := UI.panel(self, 56, 135, 542, 704, UI.BORDER, 32, Color("0c0d1af2"))
	var me := UI.row(body, 18)
	UI.slot(me, Session.chosen_seat % 5, 0, 84)
	var name_box := UI.col(me, 4)
	UI.expand(name_box)
	UI.label(name_box, Settings.player_name, 32, UI.CREAM, true, true)
	UI.label(name_box, "#" + Session.profile.Tag, 19, UI.MINT)
	UI.rule(body)
	UI.label(body, "Break their Core.", 40, UI.GOLD, false, true)
	(
		UI
		. copy(
			body,
			"Take one of five roles. Win your duel to hit a tower. Once a bridge opens, your next hit reaches the Core.",
			22,
			UI.CREAM
		)
	)
	UI.space(body)
	if not Settings.pending_code.is_empty():
		UI.button(body, "Rejoin  " + Settings.pending_code, Nav.go.bind("reconnect"), 0, true)
	UI.button(body, "Play    →", Nav.go.bind("setup"), 0, true, 74, 28)
	var actions := UI.grid(body, 2)
	UI.button(actions, "Friends", Nav.show.bind("friends"))
	UI.button(actions, "Career", Nav.show.bind("profile"))
	UI.button(actions, "Game library", Nav.show.bind("book"))
	UI.button(actions, "How to play", Nav.show.bind("map"))
	UI.label(body, "LOCAL SERVER   /   " + Settings.server, 15, UI.MUTED, true)
	var line := UI.panel(self, 786, 741, 598, 98, UI.BORDER, 18)
	var roles := UI.row(line, 14)
	for i in 5:
		UI.slot(roles, i, 0, 60)
	UI.label(roles, "5  vs  5", 29, UI.CREAM, true, true)
