extends HBoxContainer
var bars: Array[ProgressBar] = []
var values: Array[Label] = []
var side: int
var initialized := false
const Change = preload("res://match/health_change.gd")


func build(t: int, short_game: bool) -> void:
	side = t
	var color := UI.MINT if side == 0 else UI.RED
	for j in 4:
		var group := UI.col(self, 2)
		UI.expand(group)
		var label := UI.label(group, "", 16, color, true)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		values.append(label)
		var bar := ProgressBar.new()
		bar.max_value = (5000 if j == 3 else 3000) * (0.5 if short_game else 1.0)
		bar.show_percentage = false
		bar.custom_minimum_size.y = 11
		bar.add_theme_stylebox_override("background", UI.box(UI.SURFACE, UI.BORDER, 0, 2))
		bar.add_theme_stylebox_override("fill", UI.box(color, color, 0, 2))
		group.add_child(bar)
		bars.append(bar)


func update_totals(s: Dictionary) -> void:
	for j in 4:
		var hp := int(s.HP[side][j])
		var delta_hp := hp - int(bars[j].value)
		if initialized and delta_hp != 0:
			if delta_hp < 0:
				MatchAudio.tower_damage()
			Change.new().present(bars[j], delta_hp)
		bars[j].value = hp
		values[j].text = ["TOP", "MID", "BOT", "CORE"][j] + "  " + str(hp)
	initialized = true
