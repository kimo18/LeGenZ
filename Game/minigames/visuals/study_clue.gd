extends VBoxContainer
var start := 0
var words: PackedStringArray
var cells: Array = []
var previous := -1


func build(text: String, age: float) -> void:
	start = Time.get_ticks_msec() - int(age)
	words = text.split(" ")
	UI.label(self, "MEMORIZE   /   INPUT OPENS AFTER THE CLUE", 17, UI.GOLD)
	match words[0]:
		"grid", "maze", "flash":
			var n := 5 if words[0] == "maze" else 4
			var g := UI.grid(self, n, 6)
			for i in 4 if words[0] == "flash" else n * n:
				var cell := UI.label(g, str(i + 1), 22, UI.CREAM, true)
				cell.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
				cell.custom_minimum_size.y = 72
				cells.append(cell)
				paint(i, words[0] != "flash" and str(i + 1) in words)
		"tiles":
			var tiles := UI.grid(self, 3)
			var index := 0
			for item in text.trim_prefix("tiles ").split("|"):
				index += 1
				var tile := UI.label(tiles, str(index) + "    " + item, 25, UI.GOLD, true)
				tile.add_theme_stylebox_override("normal", UI.box(UI.SURFACE, UI.BORDER, 18))
		"faces":
			preload("res://minigames/visuals/visual_prompt.gd").render(self, text)
		"track":
			var track := preload("res://minigames/visuals/moving_lights.gd").new()
			track.args = words
			track.start = start
			track.custom_minimum_size.y = 384
			add_child(track)
		_:
			UI.copy(self, text, 32, UI.GOLD)


func paint(i: int, lit: bool) -> void:
	cells[i].add_theme_stylebox_override(
		"normal", UI.box(UI.MINT if lit else UI.SURFACE, UI.BORDER, 8)
	)
	cells[i].add_theme_color_override("font_color", UI.INK if lit else UI.CREAM)
	if words[0] == "maze" and lit:
		cells[i].text = "Wall"


func _process(_delta: float) -> void:
	if words.is_empty() or words[0] != "flash":
		return
	var elapsed := Time.get_ticks_msec() - start
	var index := elapsed / 650 + 1
	var active := int(words[index]) - 1 if index < words.size() and elapsed % 650 < 520 else -1
	if previous != active:
		for i in cells.size():
			paint(i, i == active)
		previous = active
