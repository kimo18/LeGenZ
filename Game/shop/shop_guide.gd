extends Control


func _ready() -> void:
	var v := UI.modal(self, "Relic catalogue", 1060, 792)
	(
		UI
		. copy(
			v,
			"Six equipment slots and one supply. Buy between duels. Owned parts reduce the price. Selling returns half of the list price.",
			19
		)
	)
	var list := UI.scroll(v)
	for i in Session.catalog.Items.size():
		var it: Dictionary = Session.catalog.Items[i]
		var row := UI.row(list, 14)
		UI.texture(row, AtlasImages.relic(i), 66, 66)
		var col := UI.col(row, 3)
		UI.expand(col)
		UI.label(col, "%s   •   %d G" % [it.Name, it.Price], 21, UI.GOLD)
		UI.copy(col, it.Effect, 18, UI.MUTED)
		if it.CD > 0:
			UI.label(row, "%d s" % it.CD, 18, UI.MINT)
