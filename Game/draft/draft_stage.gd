extends Control
var clock: Label
var main: VBoxContainer
var roster: VBoxContainer
var signature := ""
var caption: Label


func _ready() -> void:
	UI.back(self, "temple", 0.65)
	var h := UI.header(self, "Draft")
	clock = UI.label(h, "", 31, UI.GOLD)
	if Session.state.Quick:
		UI.button(h, "Next step", UI.send("skip"), 160).disabled = not Session.state.Host
	UI.button(h, "Leave", Nav.show.bind("exit"), 112)
	roster = UI.panel(self, 46, 126, 406, 720)
	var pane := UI.panel(self, 476, 126, 918, 720, UI.GOLD, 24)
	caption = UI.label(pane, "", 38, UI.CREAM, false, true)
	main = UI.scroll(pane)
	sync()


func _process(_delta: float) -> void:
	clock.text = UI.clock(ceil(Session.remaining("Left")))


func sync() -> void:
	var s := Session.state
	var key := str(
		[
			s.Phase,
			s.Seats,
			s.Slot,
			s.Banned,
			s.Ban,
			s.Favorite,
			s.Hero,
			s.Skills,
			s.Specialty,
			s.Gold
		]
	)
	if key == signature:
		return
	signature = key
	if s.Phase != "Loadout" and Nav.panel == "shop":
		Nav.dismiss()
	UI.clear(roster)
	UI.clear(main)
	var seat := int(s.Slot)
	var role := seat % 5
	var t := seat / 5
	UI.label(roster, ["BLUE", "RED"][t] + "   /   YOUR LINEUP", 20, UI.MINT if t == 0 else UI.RED)
	UI.rule(roster)
	for j in 5:
		var i := j + t * 5
		var p: Dictionary = s.Seats[i]
		var line := UI.row(roster, 12)
		UI.slot(line, j, int(p.Hero), 68)
		var box := UI.col(line, 1)
		UI.expand(box)
		UI.label(box, Session.catalog.Roles[j], 20, UI.GOLD if i == seat else UI.CREAM)
		UI.label(box, p.Name, 17, UI.MUTED, true)
		if s.Phase == "Seats" and i != seat:
			UI.button(
				line,
				"Accept" if int(p.Swap) == seat else "Swap",
				UI.send("seat", i),
				94,
				false,
				50,
				17
			)
	UI.space(roster)
	UI.label(roster, "YOUR ROLE", 16, UI.MUTED)
	UI.label(roster, Session.catalog.Roles[role], 34, UI.GOLD, false, true)
	UI.label(roster, "%d G   •   Level 1" % s.Gold, 22, UI.CREAM)
	match s.Phase:
		"Seats":
			caption.text = "01   /   Confirm your role"
			(
				UI
				. copy(
					main,
					"Your current seat is confirmed automatically. Select Swap and wait for the other player to accept, or swap with a bot immediately."
				)
			)
			for j in 5:
				var bar := UI.row(main)
				UI.slot(bar, j, 0, 64)
				UI.label(
					bar,
					[
						"Top   •   Memory   •   300 HP",
						"Roam   •   Strategy   •   150 HP or help",
						"Middle   •   Knowledge   •   300 HP",
						"Bottom   •   Speed   •   150 HP",
						"Bottom   •   Teamwork   •   150 HP"
					][j],
					22,
					UI.GOLD if role == j else UI.CREAM,
					true
				)
			(
				UI
				. copy(
					main,
					"Next, everyone bans one game. Then choose a favorite, a champion and two shared skills.",
					19,
					UI.MINT
				)
			)
		"Bans", "Picks":
			caption.text = (
				"02   /   Ban one game" if s.Phase == "Bans" else "03   /   Choose a favorite"
			)
			preload("res://draft/game_selection.gd").render(main, s, role)
		"Loadout":
			caption.text = "04   /   Prepare for battle"
			preload("res://draft/champion_selection.gd").render(main, s, role)
			preload("res://draft/skill_selection.gd").render(main, s)
			UI.button(main, "Shop   •   %d G" % s.Gold, Nav.show.bind("shop"), 0, true)
