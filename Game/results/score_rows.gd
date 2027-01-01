extends RefCounted


static func render(v: Node, s: Dictionary) -> void:
	var list := UI.scroll(v)
	list.add_theme_constant_override("separation", 5)
	for i in 10:
		var p: Dictionary = s.Seats[i]
		var h := UI.row(list, 12)
		var team := i / 5
		UI.slot(h, i % 5, int(p.Hero), 50)
		UI.label(
			h, ["Blue", "Red"][team] + "   " + p.Name, 18, UI.MINT if team == 0 else UI.RED, true
		)
		UI.label(h, Session.catalog.Roles[i % 5], 17, UI.CREAM, true)
		UI.label(h, "%d wins    %d assists" % [p.Wins, p.Assists], 17, UI.MUTED, true)
		var result: String = "Bot" if p.Bot else "Online" if p.Connected else "Away"
		if s.Phase == "Results":
			result = "%d / %d right" % [p.Right, p.Attempts]
		UI.label(h, result, 17, UI.GOLD, true)
