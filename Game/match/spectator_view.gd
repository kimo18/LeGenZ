extends Control
var caption: Label
var status: Label


func _ready() -> void:
	UI.back(self, "bridges", 0.22)
	var v := UI.panel(self, 60, 48, 1320, 165, UI.GOLD)
	caption = UI.label(v, "Waiting for delayed match updates", 32, UI.CREAM, false, true)
	status = UI.label(v, "", 22, UI.MINT)
	var f := UI.panel(self, 60, 738, 1320, 110)
	UI.button(f, "Leave broadcast", Nav.return_home)
	sync()


func sync() -> void:
	var s := Session.state
	if not s.has("HP"):
		return
	caption.text = (
		"10 s delay    /    " + s.Stage + "   •   " + UI.clock(s.Clock / 1000) + "    " + s.Notice
	)
	status.text = (
		"BLUE   %d  /  %d  /  %d   •   Core %d      |      RED   %d  /  %d  /  %d   •   Core %d"
		% (s.HP[0] + s.HP[1])
	)
