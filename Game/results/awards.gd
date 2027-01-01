extends Control


func _ready() -> void:
	var body := UI.modal(self, "Match awards", 930, 704)
	var list := UI.scroll(body)
	var s := Session.state
	if s.Awards == null or s.Awards.is_empty():
		UI.copy(list, "No qualifying performances this match.")
		return
	for award in s.Awards:
		UI.label(list, award.Title, 20, UI.GOLD)
		var names := PackedStringArray()
		for idx in award.Slots:
			names.append(s.Seats[int(idx)].Name)
		UI.copy(list, "  •  ".join(names), 22, UI.CREAM)
		UI.rule(list)
