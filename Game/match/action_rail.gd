extends VBoxContainer
var signature := ""
var note: Label
var stats: Label


func sync() -> void:
	var s := Session.state
	var key := str(
		[
			s.Phase,
			s.Slot,
			s.Difficulty,
			s.Route,
			s.Help,
			s.Revenge,
			s.Retreat,
			s.Vote,
			s.Event,
			s.Game,
			s.Step if s.Game == 52 else 0,
			s.Level,
			s.get("Suggest") != null,
			s.get("Offer", ""),
			s.get("Volunteer", false),
			s.Paused,
			s.Left <= 3000,
			s.Final
		]
	)
	if signature != key:
		signature = key
		build(s)
	var lane: int = [0, int(s.Route), 1, 2, 2][int(s.Slot) % 5]
	var team := int(s.Slot) / 5
	stats.text = (
		"%s   •   %d HP   +%d shield"
		% [["Top", "Mid", "Bot"][lane], s.HP[team][lane], s.Shield[team][lane]]
	)
	note.text = s.Last if s.Last != "" else s.Notice
	note.tooltip_text = note.text


func build(s: Dictionary) -> void:
	UI.clear(self)
	add_theme_constant_override("separation", 9)
	var me := int(s.Slot)
	var role := me % 5
	var row := UI.row(self, 14)
	UI.slot(row, role, int(s.Hero), 76)
	var details := UI.col(row, 3)
	UI.expand(details)
	UI.label(details, Session.catalog.Champions[role][int(s.Hero)], 26, UI.CREAM, true, true)
	UI.label(details, Session.catalog.Roles[role], 17, UI.MINT, true)
	stats = UI.label(self, "", 18, UI.MUTED, true)
	UI.rule(self)
	var scroll := UI.scroll(self)
	match s.Phase:
		"Farm":
			UI.label(scroll, "NEXT FARM QUESTION", 16, UI.GOLD)
			var d := UI.row(scroll, 5)
			for i in 3:
				UI.button(
					d,
					["Easy", "Medium", "Hard"][i],
					UI.send("difficulty", i),
					0,
					i == int(s.Difficulty),
					50,
					16
				)
			UI.copy(
				scroll,
				"Choose a difficulty for the next draw. Correct answers earn 10, 20 or 35 gold.",
				17
			)
		"Plan":
			UI.label(scroll, "PLAN TOGETHER", 17, UI.GOLD)
			UI.copy(
				scroll,
				(
					s.Preview
					if s.Preview != ""
					else "Ping a lane, prepare an ability or make a final purchase."
				),
				18
			)
			if s.Retreat:
				UI.button(scroll, "Retreat • half hit", UI.send("retreat"))
			if s.Revenge:
				UI.button(scroll, "Call revenge", UI.send("revenge"))
		"Duel":
			var opponent: Dictionary = s.Seats[int(s.Opponent)]
			UI.label(scroll, "RIVAL    /    " + opponent.Name, 18, UI.RED, true)
			UI.label(scroll, "Your score   %d" % s.Score, 24, UI.CREAM)
			if s.Game == 15:
				UI.button(scroll, "Propose Split", UI.send("promise", 0))
				UI.button(scroll, "Threaten Steal", UI.send("promise", 1))
			if s.History != "":
				UI.copy(scroll, s.History, 18, UI.MINT)
			if s.Hint != "":
				UI.copy(scroll, s.Hint, 19, UI.GOLD)
		"Event":
			if s.Event == "Oracle":
				UI.button(scroll, "Share clue", UI.send("share"), 0, true)
			if s.Event == "Team":
				UI.label(scroll, "HIT LANE VOTE", 17, UI.GOLD)
				var vote := UI.row(scroll)
				for i in 3:
					UI.button(
						vote,
						["Top", "Mid", "Bot"][i],
						UI.send("vote", i),
						0,
						i == int(s.Vote),
						48,
						16
					)
				if s.Game == 52 and s.Step >= 2:
					for i in 5:
						var h := UI.row(scroll)
						UI.button(h, "Hit  " + str(i + 1), UI.send("share", i), 0, false, 48, 16)
						UI.button(
							h, "Guard  " + str(i + 1), UI.send("share", i + 5), 0, false, 48, 16
						)
			UI.copy(scroll, s.History, 17, UI.MINT)
	if s.Phase in ["Farm", "Plan"] and role == 1:
		if s.get("Offer", "") != "":
			UI.button(scroll, "Partner • " + s.Offer, UI.send("volunteer"), 0, s.Volunteer, 54, 16)
		UI.label(scroll, "STRATEGIST ROUTE", 16, UI.MINT)
		var choices := UI.row(scroll)
		for j in 3:
			UI.button(
				choices, ["Top", "Mid", "Bot"][j], UI.send("route", j), 0, j == int(s.Route), 48, 16
			)
	if s.Phase in ["Farm", "Plan"]:
		UI.button(self, "Relic shop   →", Nav.show.bind("shop"), 0, true, 54)
	if s.get("Suggest") != null:
		UI.button(self, "Suggest an answer", Nav.show.bind("suggest"), 0, true)
	if s.Mode == "Practice" and not s.Final:
		UI.button(self, "Practice tools", Nav.show.bind("practice"), 0, false, 48, 18)
	if not s.Final:
		UI.button(self, "Powers & gear", Nav.show.bind("powers"))
	note = UI.label(self, "", 16, UI.MUTED, true)
