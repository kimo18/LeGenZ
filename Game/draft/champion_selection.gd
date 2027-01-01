extends RefCounted
const TRAITS := [
	["Fortify lasts 3s longer", "Replay returns 10s sooner", "Reflect Fortify damage"],
	["Scout a second lane", "Solo win +25 G, loss −15 G", "Gank sooner after an assist"],
	["Elimination every 50s", "Deep Thought sooner", "Choose your ultimate topic"],
	["Start with one combo step", "Overdrive adds 5%", "Protect item combos"],
	["Repair 180 HP", "Lifeline gives 30 shield", "Hide a friend's category"]
]


static func render(parent: Node, s: Dictionary, role: int) -> void:
	var row := UI.row(parent)
	for i in 3:
		var col := UI.col(row, 5)
		UI.expand(col)
		var icon := UI.slot(col, role, i, 150)
		icon.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
		UI.button(col, Session.catalog.Champions[role][i], UI.send("hero", i), 0, int(s.Hero) == i)
		UI.copy(col, TRAITS[role][i], 16, UI.MUTED).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	UI.label(
		parent,
		(
			"Q   "
			+ s.Powers[0].Name
			+ "       W   "
			+ s.Powers[1].Name
			+ "       R   "
			+ s.Powers[2].Name
		),
		18,
		UI.MINT
	)
