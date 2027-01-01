extends Control


func _ready() -> void:
	var v := UI.modal(self, "Leave room?", 660, 360)
	UI.copy(
		v,
		"This closes your connection. If play has started, the match continues for everyone else."
	)
	UI.space(v)
	UI.button(v, "Leave and return to Hall", Nav.return_home, 0, true)
