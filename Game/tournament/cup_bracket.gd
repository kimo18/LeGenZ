extends Control
const Register = preload("res://tournament/cup_registration.gd")
const Series = preload("res://tournament/series_admission.gd")
var code: LineEdit
var grid: VBoxContainer
var team := 0
var role := 2
var details: Dictionary = {}
var busy := false


func _ready() -> void:
	var v := UI.modal(self, "Archive Cup   /   Best of three", 1200, 820)
	(
		UI
		. copy(
			v,
			"Eight teams of five. Select your team and role, then register. Share the cup code with all entrants. Refresh to see new registrations.",
			19
		)
	)
	var bar := UI.row(v)
	code = UI.field(bar, "Cup code", Session.cup_code, 8)
	UI.button(bar, "Refresh", request.bind("status"), 146)
	UI.button(bar, "New cup", request.bind("new"), 144, true)
	grid = UI.scroll(v)
	render()
	if not code.text.is_empty():
		request("status")


func request(action: String) -> void:
	if busy:
		return
	busy = true
	var response := await Register.call_cup(action, code.text, team, role)
	busy = false
	if response.has("Cup"):
		details = response
		Session.cup_code = response.Cup.Code
		code.text = Session.cup_code
		render()


func select_team(i: int) -> void:
	team = i
	render()


func select_role(i: int) -> void:
	role = i
	render()


func render() -> void:
	UI.clear(grid)
	var cup: Dictionary = details.get("Cup", {})
	var current := int(details.get("Team", -1))
	var count := int(cup.get("Count", 0))
	UI.label(
		grid,
		(
			"%d / 40 registered" % count
			+ ("     •     Your team  %d" % (current + 1) if current >= 0 else "")
		),
		22,
		UI.GOLD
	)
	if count < 40:
		var teams := UI.row(grid)
		for i in 8:
			UI.button(teams, "Team " + str(i + 1), select_team.bind(i), 0, team == i, 52, 17)
		var roles := UI.row(grid)
		for i in 5:
			var member: String = cup.Names[team][i] if cup.has("Names") else ""
			UI.button(
				roles,
				Session.catalog.Roles[i] + "\n" + ("Open" if member == "" else member),
				select_role.bind(i),
				0,
				role == i,
				68,
				17
			)
		if current < 0:
			UI.button(grid, "Register in this cup", request.bind("join"), 0, true)
		else:
			UI.button(grid, "Withdraw before kickoff", request.bind("withdraw"))
	if cup.is_empty():
		return
	if details.Ready:
		UI.button(grid, "Join series match", Series.enter.bind(cup.Code), 0, true, 64)
	if cup.Winner >= 0:
		UI.label(
			grid, "Cup champions   /   Team " + str(int(cup.Winner) + 1), 32, UI.GOLD, false, true
		)
	for i in 7:
		var series: Dictionary = cup.Matches[i]
		var a := int(series.Teams[0])
		var b := int(series.Teams[1])
		var line := UI.row(grid)
		UI.label(
			line,
			(
				"Quarterfinal  " + str(i + 1)
				if i < 4
				else "Semifinal  " + str(i - 3) if i < 6 else "Final"
			),
			19,
			UI.MINT,
			true
		)
		UI.label(line, "Team " + str(a + 1) if a >= 0 else "Waiting", 19, UI.CREAM, true)
		UI.label(line, "%d   —   %d" % series.Wins, 20, UI.GOLD, true)
		UI.label(line, "Team " + str(b + 1) if b >= 0 else "Waiting", 19, UI.CREAM, true)
