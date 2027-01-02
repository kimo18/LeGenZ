extends VBoxContainer
var pool := "SoloDuo"


func _ready() -> void:
	add_theme_constant_override("separation", 16)
	Party.updated.connect(render)
	render()


func choose(value: String) -> void:
	pool = value
	render()


func render() -> void:
	UI.clear(self)
	if Party.searching():
		pool = Party.data.Pool
	var top := UI.row(self)
	UI.label(top, "Core Siege", 42, UI.GOLD, true, true)
	UI.label(top, "RANKED    /    5 VS 5", 17, UI.MINT)
	UI.copy(self, "Two teams of five. Win duels, break towers and defend your Core. Both queues require ten human players.", 20, UI.CREAM)
	var queues := UI.row(self, 16)
	for option in ["Five", "SoloDuo"]:
		var title := "Ranked 5v5" if option == "Five" else "Solo / Duo"
		UI.button(queues, title, choose.bind(option), 0, option == pool, 64, 23).disabled = Party.searching()
	var full := pool == "Five"
	UI.copy(self, "Bring a full party of five to face another five-player party." if full else "Enter alone or with one friend. Matchmaking fills both teams and keeps every duo together.", 20)
	UI.rule(self)
	var members: Array = Party.data.get("Members", [{"Name":Settings.player_name}])
	var leader: bool = Party.data.get("Leader", true)
	var size_ok := members.size() == 5 if full else members.size() <= 2
	UI.label(self, "YOUR PARTY    %d / 5" % members.size(), 17, UI.MINT if size_ok else UI.GOLD)
	var slots := UI.row(self, 16)
	for i in 5:
		var slot := UI.col(slots, 6)
		UI.expand(slot)
		if i < members.size():
			var portrait := UI.slot(slot, Party.portrait(members[i]), 0, 95)
			portrait.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
			UI.label(slot, members[i].Name, 17, UI.CREAM, true).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		elif full or i < 2:
			UI.button(slot, "+ Invite", Nav.show.bind("friends"), 0, false, 95, 18).disabled = not leader or Party.searching()
		else:
			UI.label(slot, "◇", 42, UI.MUTED, true).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
			UI.label(slot, "Matchmaking", 16, UI.MUTED, true).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	UI.space(self)
	if Party.searching():
		UI.label(self, "Searching   •   %d players in this queue" % int(Party.data.Waiting), 19, UI.MINT)
		UI.button(self, "Cancel search", Party.request.bind("cancel"), 0, true, 60, 21)
	else:
		var hint := "Confirm your seat when a match is found. Swap roles during the draft."
		if not size_ok:
			hint = "Invite %d more to start." % (5 - members.size()) if full else "Solo / Duo accepts only one or two players."
		elif not leader:
			hint = "Your party leader starts the search."
		UI.label(self, hint, 18, UI.MUTED)
		var find := UI.button(self, "Find match", Party.request.bind("queue", "", pool), 0, true, 60, 22)
		find.disabled = not size_ok or not leader or Party.joining
