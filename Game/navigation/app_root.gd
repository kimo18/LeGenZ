extends Control
const ROUTES := {
	"awards": "results/awards",
	"messages": "social/friend_messages",
	"suggest": "match/team_suggestions",
	"accept": "lobby/ready_check",
	"practice": "match/practice_tools",
	"cup": "tournament/cup_bracket",
	"champions": "hall/champion_guide",
	"relics": "shop/shop_guide",
	"welcome": "hall/sign_in",
	"register": "hall/register",
	"activate": "hall/activate_account",
	"hall": "hall/main_hall",
	"setup": "hall/mode_selection",
	"reconnect": "network/reconnect",
	"lobby": "lobby/room_lobby",
	"draft": "draft/draft_stage",
	"battle": "match/battle_screen",
	"results": "results/match_results",
	"watch": "match/spectator_view",
	"settings": "profile/accessibility_settings",
	"friends": "social/friend_list",
	"profile": "profile/career",
	"book": "hall/game_library",
	"shop": "shop/relic_shop",
	"powers": "match/power_menu",
	"board": "match/scoreboard",
	"map": "match/bridge_map",
	"ping": "match/team_pings",
	"exit": "navigation/leave_confirmation",
	"report": "profile/report_problem"
}
var active: Control
var overlay: Control
var toast: Label
var toast_id := 0


func _ready() -> void:
	Nav.route.connect(_route)
	Nav.show_panel.connect(_show)
	Nav.close_panel.connect(_dismiss)
	Session.changed.connect(_snapshot)
	Session.problem.connect(_toast)
	Nav.go("welcome")


func _load_screen(key: String) -> Control:
	return load("res://" + ROUTES[key] + ".gd").new()


func _route(key: String) -> void:
	if is_instance_valid(active):
		$Screens.remove_child(active)
		active.queue_free()
	active = _load_screen(key)
	$Screens.add_child(active)
	active.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	if Settings.options.Motion:
		active.modulate.a = 0.35
		active.create_tween().tween_property(active, "modulate:a", 1.0, 0.16)


func _show(key: String) -> void:
	_dismiss()
	overlay = _load_screen(key)
	$Overlay.add_child(overlay)
	overlay.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)


func _dismiss() -> void:
	if is_instance_valid(overlay):
		$Overlay.remove_child(overlay)
		overlay.queue_free()
		overlay = null


func _snapshot() -> void:
	var next := "battle"
	match Session.state.Phase:
		"Lobby":
			next = "lobby"
		"Accept":
			next = "accept"
		"Removed":
			Nav.return_home()
			_toast("Seat released after the readiness check.")
			return
		"Seats", "Bans", "Picks", "Loadout":
			next = "draft"
		"Results":
			next = "results"
		"Spectator":
			next = "watch"
	if next != Nav.current:
		Nav.go(next)
	elif active.has_method("sync"):
		active.sync()
	if is_instance_valid(overlay) and overlay.has_method("sync"):
		overlay.sync()


func _toast(message: String) -> void:
	toast_id += 1
	var ticket := toast_id
	if not is_instance_valid(toast):
		toast = Label.new()
		toast.position = Vector2(180, 814)
		toast.size = Vector2(1080, 66)
		toast.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		toast.add_theme_font_size_override("font_size", 21)
		toast.add_theme_stylebox_override("normal", UI.box(UI.INK, UI.RED, 12))
		$Overlay.add_child(toast)
	toast.move_to_front()
	toast.show()
	toast.text = message
	await get_tree().create_timer(4.0).timeout
	if ticket == toast_id:
		toast.hide()


func _unhandled_key_input(event: InputEvent) -> void:
	if not event.is_pressed() or event.is_echo():
		return
	if event.keycode == KEY_ESCAPE:
		if not Nav.panel.is_empty():
			Nav.dismiss()
		else:
			Nav.show("settings")
	elif Nav.current == "battle" and Nav.panel.is_empty():
		match event.keycode:
			KEY_G:
				Nav.show("ping")
			KEY_TAB:
				Nav.show("board")
			KEY_Q, KEY_W, KEY_R, KEY_D, KEY_F:
				Live.send(
					"power", [KEY_Q, KEY_W, KEY_R, KEY_D, KEY_F].find(event.keycode), Session.target
				)
