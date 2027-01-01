extends Control
var values: Array[Label] = []
var subtitle: Label
var footer: Label


func _ready() -> void:
	var body := UI.modal(self, "The three bridges", 1130, 814)
	subtitle = UI.label(body, "", 21, UI.GOLD, true)
	var map := UI.texture(body, load("res://art/bridges.png"), 1060, 498)
	for i in 6:
		var stripe := PanelContainer.new()
		var t := i / 3
		stripe.add_theme_stylebox_override(
			"panel", UI.box(UI.INK, UI.MINT if t == 0 else UI.RED, 10)
		)
		UI.place(stripe, map, 180 + 520 * t, 67 + (i % 3) * 143, 180, 54)
		var val := UI.label(stripe, "", 20, UI.MINT if t == 0 else UI.RED, true)
		val.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		values.append(val)
	footer = UI.copy(body, "", 20, UI.CREAM)
	sync()


func sync() -> void:
	var hp: Array = Session.state.get("HP", [[3000, 3000, 3000, 5000], [3000, 3000, 3000, 5000]])
	subtitle.text = (
		"Blue Core   %d HP                    Win a duel to hit a tower                    Red Core   %d HP"
		% [hp[0][3], hp[1][3]]
	)
	for i in 6:
		var n := int(hp[i / 3][i % 3])
		values[i].text = ["TOP", "MID", "BOT"][i % 3] + ("  " + str(n) if n > 0 else "  OPEN")
	footer.text = "Guardians and Scholars hit for 300. Other roles hit for 150. All hits land together. Destroy a tower, then win on that bridge to hit the 5,000 HP Core. Each minute ends with farming and planning."
	if Session.state.has("Buffs"):
		footer.text = (
			Session.state.Notice
			+ "\nBlue buffs   "
			+ Session.state.Buffs[0]
			+ "      /      Red buffs   "
			+ Session.state.Buffs[1]
		)
