extends Control
const Enter = preload("res://network/room_admission.gd")
var mode: String
var modes: HBoxContainer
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
const MODES := ["Practice", "Private", "Join", "Ranked", "Watch"]
const HELP := [
	"Try a champion against nine bots. Pause any time. No rank or mastery.",
	"Create a code for your friends. Empty seats become bots when the host starts.",
	"Enter a room code and choose an open seat.",
	"Ten people required. Your chosen role gets a separate placement and rank on this server.",
	"Follow a room ten seconds behind live play. Only public map information is shown."
]


func _ready() -> void:
	preload("res://hall/hall_navigation.gd").build(self, true)
	modes = UI.row(UI.panel(self, 360, 121, 1056, 94, UI.BORDER, 16))
	setup = UI.panel(self, 360, 230, 1056, 650, UI.GOLD, 24)
	setup.add_theme_constant_override("separation", 10)
	role = Session.chosen_seat % 5
	team = Session.chosen_seat / 5
	Party.updated.connect(_party_changed)
	select(2 if Session.chosen_mode == "Join" and not Session.chosen_code.is_empty() and not Party.searching() else 3)


func _party_changed() -> void:
	if Party.searching() and mode != "Ranked":
		select(3)


func select(i: int) -> void:
	if Party.searching() and i != 3:
		Session.problem.emit("Cancel your search before changing modes.")
		return
	mode = MODES[i]
	Session.chosen_mode = mode
	UI.clear(modes)
	UI.button(modes, "Core Siege   ▾", select.bind(3), 0, i == 3, 60, 22)
	UI.button(modes, "Practice", select.bind(0), 0, i == 0, 60, 22)
	UI.button(modes, "Custom", select.bind(1), 0, i in [1, 2, 4], 60, 22)
	UI.clear(setup)
	if mode == "Ranked":
		var ranked := preload("res://hall/ranked_selection.gd").new()
		ranked.size_flags_vertical = SIZE_EXPAND_FILL
		setup.add_child(ranked)
		return
	if mode != "Practice":
		var tabs := UI.row(setup)
		for j in [1, 2, 4]:
			UI.button(tabs, MODES[j] if j != 1 else "Create", select.bind(j), 0, j == i, 46, 18)
	else:
		UI.label(setup, "Practice", 34, UI.GOLD, false, true)
	UI.copy(setup, HELP[i], 19, UI.CREAM)
	if mode in ["Join", "Watch"]:
		code = UI.field(setup, "Room code", Session.chosen_code, 8)
		code.text_changed.connect(func(v): Session.chosen_code = v)
	if mode != "Watch":
		UI.label(setup, "CHOOSE YOUR ROLE", 17, UI.MINT)
		var portraits := UI.row(setup)
		var buttons := UI.row(setup)
		for j in 5:
			var icon := UI.slot(portraits, j, 0, 116)
			icon.custom_minimum_size.y = 120
			icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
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
			. get(mode, "Enter")
		),
		_enter,
		0,
		true,
		58,
		22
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
	if Party.data.get("Members", []).size() > 1:
		Session.problem.emit("Leave your ranked party before entering a separate room.")
		return
	var action: String = (
		{"Join": "join", "Watch": "watch", "Practice": "create", "Private": "create"}
		. get(mode, "create")
	)
	Session.chosen_seat = role + 5 * team if mode in ["Join", "Private"] else role
	confirm.disabled = true
	var fast: bool = action == "create" and quick.button_pressed
	var small: bool = action == "create" and short_game.button_pressed
	if not await Enter.enter(action, mode, Session.chosen_code, Session.chosen_seat, fast, small):
		confirm.disabled = false
