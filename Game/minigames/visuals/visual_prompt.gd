extends RefCounted


static func render(root: Node, art: String) -> void:
	var args := art.split(" ")
	match args[0]:
		"circle", "horizontal", "vertical":
			var flag := preload("res://minigames/visuals/flag_geometry.gd").new()
			flag.description = args
			flag.custom_minimum_size.y = 150
			root.add_child(flag)
		"compare":
			var g := UI.grid(root, 4, 3)
			for text in art.trim_prefix("compare ").split("|"):
				UI.label(g, text, 16, UI.GOLD, true).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		"faces":
			var h := UI.row(root, 16)
			h.alignment = BoxContainer.ALIGNMENT_CENTER
			for tile in art.trim_prefix("faces ").split("|"):
				var parts := tile.split(":")
				var v := UI.col(h, 4)
				var id := int(parts[0])
				UI.slot(v, id % 5, id / 5, 134)
				if parts.size() > 1:
					UI.label(v, parts[1], 22, UI.MINT).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		"ink":
			var ink: Color = [UI.RED, UI.MINT, UI.GOLD, Color("70afff")][int(args[1])]
			UI.label(root, args[2], 57, ink).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		"diamond", "ring":
			UI.label(root, "◆" if art == "diamond" else "○", 85, UI.GOLD).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		"sketch":
			UI.label(root, "△      ⌣      ○      □      ▯", 44, UI.MINT).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
