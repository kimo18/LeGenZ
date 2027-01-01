extends Control
const Health = preload("res://match/health_display.gd")
const Clock = preload("res://match/round_clock.gd")
const Rail = preload("res://match/action_rail.gd")
const Stage = preload("res://match/challenge_stage.gd")
var health: Array = []
var rail: VBoxContainer
var stage: VBoxContainer
var phase: Label
var info: Label
var alert: Label
var wallet: Label
var progress: Label
var background: TextureRect
var last_bg := ""


func _ready() -> void:
	background = TextureRect.new()
	background.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	background.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	UI.fill(background, self)
	UI.veil(self, 0.55)
	var s := Session.state
	var mine := int(s.Slot) / 5
	for j in 2:
		var side := mine if j == 0 else 1 - mine
		var block := UI.panel(
			self, 26 + 775 * j, 18, 613, 111, UI.MINT if side == 0 else UI.RED, 14
		)
		block.add_theme_constant_override("separation", 4)
		var line := UI.row(block)
		UI.label(
			line,
			["BLUE", "RED"][side] + "    /    " + ("YOUR TEAM" if j == 0 else "RIVALS"),
			16,
			UI.MINT if side == 0 else UI.RED,
			true
		)
		var totals := Health.new()
		block.add_child(totals)
		totals.build(side, s.Short)
		health.append(totals)
	UI.place(Clock.new(), self, 663, 16, 114, 114)
	var left: bool = Settings.options.Left
	var board := UI.panel(self, 412 if left else 26, 148, 1002, 638, UI.GOLD, 20, Color("0e1020f5"))
	var headline := UI.row(board)
	phase = UI.label(headline, "", 19, UI.MINT, true)
	info = UI.label(headline, "", 18, UI.GOLD)
	UI.rule(board)
	stage = Stage.new()
	stage.size_flags_vertical = SIZE_EXPAND_FILL
	board.add_child(stage)
	alert = UI.label(board, "", 18, UI.MINT, true)
	var sidebox := UI.panel(self, 26 if left else 1048, 148, 366, 638, UI.BORDER, 16, UI.INK)
	rail = Rail.new()
	sidebox.add_child(rail)
	rail.size_flags_vertical = SIZE_EXPAND_FILL
	var footer := UI.panel(self, 26, 802, 1388, 78, UI.BORDER, 10, UI.INK)
	var row := UI.row(footer, 8)
	wallet = UI.label(row, "", 21, UI.GOLD, true)
	progress = UI.label(row, "", 17, UI.MUTED, true)
	for pair in [
		["Map", "map"],
		["Scores", "board"],
		["Ping", "ping"],
		["Settings", "settings"],
		["Leave", "exit"]
	]:
		UI.button(row, pair[0], Nav.show.bind(pair[1]), 110, false, 50, 17)
	if s.Mode == "Practice":
		UI.button(row, "Pause / Play", UI.send("pause"), 141, false, 50, 17)
	sync()


func sync() -> void:
	var s := Session.state
	if s.Phase == "Duel" and Nav.panel == "shop":
		Nav.dismiss()
	var bg: String = s.Event if s.Event != "" else "arena"
	if last_bg != bg:
		last_bg = bg
		if bg == "arena":
			background.texture = load("res://art/bridges.png")
		else:
			background.texture = AtlasImages.cell(
				"dragon", 2, 2, {"Dragon": 0, "Oracle": 1, "Titan": 2}.get(bg, 3)
			)
	for totals in health:
		totals.update_totals(s)
	phase.text = (
		"%s   /   %s   •   %s"
		% [
			UI.clock(s.Clock / 1000.0),
			s.Phase.to_upper(),
			s.GameName if s.GameName != "" else "Choose a plan"
		]
	)
	info.text = "PAUSED" if s.Paused else "%ds in phase" % ceili(s.Left / 1000.0)
	if s.Card != null and s.Total <= 12 and not s.IsFarm:
		info.text = "Step %d / %d    •    " % [s.Step, s.Total] + info.text
	wallet.text = "%d G    /    Lv %d    /    %d XP" % [s.Gold, s.Level, s.XP]
	progress.text = "Room  " + s.Code + "   •   " + s.Mode
	progress.tooltip_text = progress.text
	alert.text = ""
	for msg in [
		s.Warning,
		s.Note,
		s.Ping,
		s.Advice,
		s.Hint,
		s.Preview,
		s.Feedback if Settings.options.Captions else "",
		s.Notice
	]:
		if msg != "":
			alert.text = msg
			break
	alert.tooltip_text = alert.text
	rail.sync()
	stage.sync()
