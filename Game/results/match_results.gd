extends Control


func _ready() -> void:
	Settings.pending_code = ""
	Settings.save()
	var s := Session.state
	UI.back(self, "bridges", 0.48)
	var v := UI.panel(self, 142, 35, 1156, 830, UI.GOLD, 24)
	var top := UI.row(v)
	var won := int(s.Winner) == int(s.Slot) / 5
	UI.label(
		top, "Draw" if s.Winner < 0 else "Victory" if won else "Defeat", 48, UI.GOLD, true, true
	)
	UI.label(top, s.Notice + "   /   " + UI.clock(s.Clock / 1000), 26, UI.CREAM)
	UI.label(
		v,
		(
			"Blue Core   %d HP       /       Red Core   %d HP       •       %s"
			% [s.HP[0][3], s.HP[1][3], s.Mode]
		),
		19,
		UI.MINT
	)
	preload("res://results/score_rows.gd").render(v, s)
	var actions := UI.row(v)
	UI.button(actions, "Match awards", Nav.show.bind("awards"), 0, false, 58)
	UI.button(actions, "Return to Hall", Nav.return_home, 0, true, 58)
