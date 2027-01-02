extends Control
const Enter = preload("res://network/room_admission.gd")
var mode: String
var private_quick := false
var private_short := false
var practice_short := true
var setup: VBoxContainer
var code: LineEdit
var quick: CheckButton
var short_game: CheckButton
var confirm: Button
var team := 0
var role := 2
const MODES := ["Practice", "Private", "Join", "Casual", "Ranked", "Watch"]
const HELP := [
	"Try a champion against nine bots. Pause any time. No rank or mastery.",
	"Create a code for your friends. Empty seats become bots when the host starts.",
	"Enter a room code and choose an open seat.",
	"Join the next local lobby with your role. The host can fill gaps with bots.",
	"Ten people required. Your chosen role gets a separate placement and rank on this server.",
	"Follow a room ten seconds behind live play. Only public map information is shown."
]


func _ready() -> void:
	UI.back(self, "hall", 0.65)
	var h := UI.header(self, "Choose a mode")
	UI.button(h, "‹   Hall", Nav.go.bind("hall"), 128)
	var modes := UI.panel(self, 58, 133, 394, 704)
	UI.label(modes, "Play", 42, UI.CREAM, false, true)
	for i in MODES.size():
		UI.button(modes, MODES[i], select.bind(i), 0, false, 62, 23)
	UI.button(modes, "Tournament", Nav.show.bind("cup"), 0, false, 62, 23)
	UI.space(modes)
	UI.copy(modes, "Share a private room code to play with friends.", 18, UI.MINT)
	setup = UI.panel(self, 480, 133, 900, 704, UI.GOLD, 28)
	role = Session.chosen_seat % 5
	team = Session.chosen_seat / 5
	select(maxi(0, MODES.find(Session.chosen_mode)))


func select(i: int) -> void:
	mode = MODES[i]
	Session.chosen_mode = mode
	UI.clear(setup)
	UI.label(setup, mode, 40, UI.GOLD, false, true)
	UI.copy(setup, HELP[i], 21, UI.CREAM)
	if mode in ["Join", "Watch"]:
		code = UI.field(setup, "Room code", Session.chosen_code, 8)
		code.text_changed.connect(func(v): Session.chosen_code = v)
	if mode != "Watch":
		UI.label(setup, "CHOOSE YOUR ROLE", 17, UI.MINT)
		var portraits := UI.row(setup)
		var buttons := UI.row(setup)
		for j in 5:
			var icon := UI.slot(portraits, j, 0, 144)
			icon.custom_minimum_size.y = 152
			UI.expand(icon)
			UI.button(buttons, Session.catalog.Roles[j], choose_role.bind(j), 0, j == role, 54, 18)
		UI.label(
			setup,
			[
				"Guard top • Recall patterns and shield towers.",
				"Roam • Win logic duels or assist a friend.",
				"Hold middle • Answer trivia and remove wrong choices.",
				"Fight bottom • Chain fast, accurate inputs.",
				"Support bottom • Give clues and repair towers."
			][role],
			19,
			UI.MUTED
		)
	if mode in ["Private", "Join"]:
		var sides := UI.row(setup)
		UI.button(sides, "Blue", choose_side.bind(0), 0, team == 0)
		UI.button(sides, "Red", choose_side.bind(1), 0, team == 1)
	if mode in ["Practice", "Private"]:
		var flags := UI.row(setup)
		quick = toggle(flags, "Quick draft", mode == "Practice" or private_quick)
		quick.toggled.connect(func(on): private_quick = on)
		quick.disabled = mode == "Practice"
		short_game = toggle(
			flags, "Half building HP", practice_short if mode == "Practice" else private_short
		)
		if mode == "Practice":
			short_game.toggled.connect(func(on): practice_short = on)
		else:
			short_game.toggled.connect(func(on): private_short = on)
	UI.space(setup)
	confirm = UI.button(
		setup,
		(
			{
				"Practice": "Open practice room",
				"Private": "Create room",
				"Join": "Join room",
				"Watch": "Watch match"
			}
			. get(mode, "Find local players")
		),
		_enter,
		0,
		true,
		68,
		24
	)


func toggle(parent: Node, title: String, initial: bool) -> CheckButton:
	var b := CheckButton.new()
	b.text = title
	b.button_pressed = initial
	b.add_theme_font_size_override("font_size", 20)
	b.custom_minimum_size = Vector2(280, 52)
	parent.add_child(b)
	return b


func choose_role(i: int) -> void:
	role = i
	select(MODES.find(mode))


func choose_side(i: int) -> void:
	team = i
	select(MODES.find(mode))


func _enter() -> void:
	var action: String = (
		{"Join": "join", "Watch": "watch", "Practice": "create", "Private": "create"}
		. get(mode, "queue")
	)
	Session.chosen_seat = role + 5 * team if mode in ["Join", "Private"] else role
	confirm.disabled = true
	var fast: bool = action == "create" and quick.button_pressed
	var small: bool = action == "create" and short_game.button_pressed
	if not await Enter.enter(action, mode, Session.chosen_code, Session.chosen_seat, fast, small):
		confirm.disabled = false
