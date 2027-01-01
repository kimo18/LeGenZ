extends RefCounted


static func render(parent: Node, s: Dictionary, role: int) -> void:
	var ban: bool = s.Phase == "Bans"
	var chosen := int(s.Ban if ban else s.Favorite)
	UI.copy(
		parent,
		(
			"Remove a title for both teams. Duplicate bans count once."
			if ban
			else "Each favorite gets 35%. Other legal games share the rest."
		)
	)
	if chosen > 0:
		UI.label(parent, "Selected   •   " + Session.catalog.Names[chosen], 23, UI.MINT)
	var g := UI.grid(parent, 3)
	var order := [role]
	if ban:
		for i in 6:
			if i != role:
				order.append(i)
	for group in order:
		for id in range(1, 53):
			if DraftPool.role(id) != group:
				continue
			var b := UI.button(
				g,
				Session.catalog.Names[id],
				UI.send("ban" if ban else "pick", id),
				0,
				id == chosen,
				54,
				17
			)
			b.disabled = (
				(ban and chosen > 0 and id != chosen)
				or (s.Banned != null and s.Banned.has(float(id)) and id != chosen)
			)
