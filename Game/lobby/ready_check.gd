extends Control
var clock: Label
var status: Label
var accept: Button


func _ready() -> void:
	UI.back(self, "hall", 0.55)
	var v := UI.panel(self, 320, 184, 800, 524, UI.GOLD, 36)
	UI.label(v, "Match found", 48, UI.CREAM, false, true)
	(
		UI
		. copy(
			v,
			"Confirm your seat before time runs out. All ten players must be ready before the draft begins."
		)
	)
	clock = UI.label(v, "", 36, UI.GOLD)
	status = UI.label(v, "", 21, UI.MINT)
	UI.space(v)
	accept = UI.button(v, "Accept", UI.send("accept"), 0, true, 62)
	UI.button(v, "Decline", Nav.return_home)
	sync()


func sync() -> void:
	var s := Session.state
	var count := 0
	for p in s.Seats:
		if p != null and p.Ready:
			count += 1
	status.text = "%d of 10 ready   /   %s" % [count, Session.catalog.Roles[int(s.Slot) % 5]]
	accept.disabled = s.Seats[int(s.Slot)].Ready
	accept.text = "Waiting for others" if accept.disabled else "Accept"


func _process(_delta: float) -> void:
	clock.text = "%d seconds" % ceili(Session.remaining("Left"))
