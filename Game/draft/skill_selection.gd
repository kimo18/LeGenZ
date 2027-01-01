extends RefCounted


static func render(parent: Node, s: Dictionary) -> void:
	UI.label(parent, "SHARED SKILLS   /   CHOOSE TWO", 17, UI.GOLD)
	for i in 2:
		var row := UI.row(parent, 6)
		UI.label(row, ["D", "F"][i], 18, UI.MINT)
		for j in 8:
			var b := UI.button(
				row,
				Session.catalog.Shared[j],
				UI.send("skill", j, i),
				0,
				j == int(s.Skills[i]),
				48,
				16
			)
			b.disabled = int(s.Skills[1 - i]) == j
	UI.label(parent, "LEVEL 3 SPECIALTY", 17, UI.GOLD)
	var perks := UI.row(parent)
	for j in 3:
		UI.button(
			perks,
			["Focus   +5% XP", "Trade   +5% farm", "Hold   +30 shield"][j],
			UI.send("specialty", j),
			0,
			int(s.Specialty) == j,
			50,
			17
		)
