extends Control


func _ready() -> void:
	var v := UI.modal(self, "Practice tools", 936, 750)
	var s := Session.state
	(
		UI
		. copy(
			v,
			"Try an ability at level 10, replay this duel or choose a game for the next regular round. Practice never changes your rank."
		)
	)
	UI.button(
		v, "Reset cooldowns   /   Level 10   /   20,000 G", use_tool.bind("practice_reset", 0)
	)
	if s.Phase == "Duel":
		UI.button(v, "Restart this round", use_tool.bind("practice_repeat", 0), 0, true)
	if s.Phase in ["Farm", "Plan"]:
		UI.button(v, "Skip this phase", use_tool.bind("practice_skip", 0), 0, true)
		var grid := UI.grid(UI.scroll(v), 2)
		for id in range(1, 53):
			if DraftPool.role(id) == int(s.Slot) % 5:
				var b := UI.button(
					grid, Session.catalog.Names[id], use_tool.bind("practice_game", id)
				)
				b.disabled = s.Banned != null and s.Banned.has(float(id))


func use_tool(action: String, id: int) -> void:
	Live.send(action, id)
	Nav.dismiss()
