extends Control
var body: VBoxContainer


func _ready() -> void:
	var page := UI.modal(self, "Champions", 1150, 760)
	var bar := UI.row(page)
	for i in 5:
		UI.button(bar, Session.catalog.Roles[i], render.bind(i))
	body = UI.scroll(page)
	render(Session.chosen_seat % 5)


func render(role: int) -> void:
	UI.clear(body)
	var traits := preload("res://draft/champion_selection.gd").TRAITS
	for j in 3:
		var line := UI.row(body, 24)
		UI.slot(line, role, j, 125)
		var col := UI.col(line)
		UI.expand(col)
		UI.label(col, Session.catalog.Champions[role][j], 27, UI.GOLD, false, true)
		UI.label(col, traits[role][j], 19, UI.CREAM)
		UI.label(col, " • ".join(Session.catalog.Abilities[role]), 17, UI.MUTED)
	UI.button(body, "Practice as " + Session.catalog.Roles[role], practice.bind(role), 0, true)


func practice(role: int) -> void:
	Session.chosen_seat = role
	Session.chosen_mode = "Practice"
	Nav.go("setup")
