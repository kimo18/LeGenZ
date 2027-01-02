extends Control
var seats: Array[VBoxContainer] = []
var start: Button
var signature := ""
var info: Label


func _ready() -> void:
	UI.back(self, "bridges", 0.69)
	var h := UI.header(self, Session.state.Mode + "  /  Lobby")
	if Session.state.Mode == "Private":
		UI.button(h, "Invite friends", Nav.show.bind("friends"), 190)
	UI.button(h, "Leave", Nav.show.bind("exit"), 124)
	var row := UI.panel(self, 46, 112, 1348, 104, UI.GOLD, 18)
	var line := UI.row(row, 20)
	if Session.state.Mode == "Ranked":
		UI.label(line, "Assembling teams", 30, UI.GOLD, true, true)
	elif Session.state.Mode == "Practice":
		UI.label(line, "Solo practice", 33, UI.CREAM, false, true)
		UI.label(line, "One player and nine bots", 18, UI.MINT)
	else:
		UI.label(line, "ROOM CODE", 18, UI.MINT)
		UI.label(line, Session.state.Code, 40, UI.CREAM, false, true)
		UI.button(line, "Copy", _copy, 104)
	UI.space(line)
	info = UI.label(line, "", 19, UI.MUTED)
	for t in 2:
		var panel := UI.panel(self, 46 + 682 * t, 240, 666, 508, UI.MINT if t == 0 else UI.RED)
		UI.label(panel, ["BLUE TEAM", "RED TEAM"][t], 21, UI.MINT if t == 0 else UI.RED)
		seats.append(UI.col(panel, 10))
	var footer := UI.panel(self, 46, 770, 1348, 100)
	var actions := UI.row(footer)
	UI.label(
		actions, "Ready check starts when everyone connects." if Session.state.Mode == "Ranked" else "Select any open seat to move. The host starts the draft.", 20, UI.MUTED, true
	)
	start = UI.button(actions, "Start draft", UI.send("start"), 364, true, 56, 22)
	sync()


func _copy() -> void:
	DisplayServer.clipboard_set(Session.state.Code)
	Session.problem.emit("Copied room code.")


func sync() -> void:
	var s := Session.state
	var key := JSON.stringify(s.Seats) + str(s.Host)
	if key == signature:
		return
	signature = key
	var count := 0
	for t in 2:
		UI.clear(seats[t])
		for role in 5:
			var i := role + t * 5
			var p: Variant = s.Seats[i]
			var line := UI.row(seats[t], 14)
			UI.slot(line, role, 0, 72)
			var box := UI.col(line, 0)
			UI.expand(box)
			UI.label(box, Session.catalog.Roles[role], 21, UI.CREAM)
			UI.label(box, ["Top", "Roaming", "Middle", "Bottom", "Bottom"][role], 17, UI.MUTED)
			if p != null:
				count += 1
				UI.label(
					line,
					p.Name + ("  •  You" if int(s.Slot) == i else ""),
					21,
					UI.GOLD if int(s.Slot) == i else UI.CREAM,
					true
				)
			elif s.Mode in ["Tournament", "Ranked"]:
				UI.label(line, "Reserved", 20, UI.MUTED)
			else:
				UI.button(line, "Take seat", UI.send("seat", i), 190)
	info.text = (
		"%d / 10 players     •     %s     •     %s"
		% [
			count,
			"Quick draft" if s.Quick else "2 min draft",
			"Half HP" if s.Short else "Standard HP"
		]
	)
	if s.Mode == "Ranked":
		start.disabled = true
		start.text = "Waiting for players…"
		return
	start.disabled = not s.Host or s.Mode in ["Ranked", "Tournament"] and count < 10
	start.text = (
		"Waiting for host"
		if not s.Host
		else (
			"Need 10 players"
			if s.Mode in ["Ranked", "Tournament"] and count < 10
			else "Start   •   Fill %d with bots" % (10 - count) if count < 10 else "Start draft"
		)
	)
