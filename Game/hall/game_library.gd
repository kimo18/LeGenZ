extends Control


func _ready() -> void:
	var v := UI.modal(self, "Game library", 1130, 790)
	(
		UI
		. copy(
			v,
			"These games are drawn during a match. Ban one in draft, then pick a favorite for your role."
		)
	)
	var content := UI.scroll(v)
	for role in 6:
		UI.label(
			content,
			Session.catalog.Roles[role] if role < 5 else "Team events",
			26,
			UI.GOLD,
			false,
			true
		)
		var grid := UI.grid(content, 3)
		for i in range(1, Session.catalog.Names.size()):
			if DraftPool.role(i) == role:
				UI.label(grid, "%02d    %s" % [i, Session.catalog.Names[i]], 19, UI.CREAM, true).custom_minimum_size.y = 46
