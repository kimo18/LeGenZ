extends Control
const Login = preload("res://network/device_sign_in.gd")
const Sync = preload("res://profile/profile_sync.gd")
var player: LineEdit
var endpoint: LineEdit
var submit: Button


func _ready() -> void:
	UI.back(self, "hall", 0.13)
	var body := UI.panel(self, 66, 106, 538, 686, UI.GOLD, 36, Color("0d0e1dec"))
	UI.texture(body, load("res://art/crest.svg"), 68, 68).size_flags_horizontal = SIZE_SHRINK_BEGIN
	UI.label(body, "LeGenZ", 76, UI.CREAM, false, true)
	UI.label(body, "FIVE FRIENDS.  ONE CORE.", 21, UI.MINT)
	UI.space(body)
	UI.label(body, "DISPLAY NAME", 16, UI.MUTED)
	player = UI.field(body, "Choose a name", Settings.player_name, 18)
	var host_row := UI.row(body)
	UI.label(host_row, "LOCAL HOST", 16, UI.MUTED, true)
	endpoint = UI.field(body, "Host address", Settings.server, 160)
	if OS.has_feature("web"):
		endpoint.editable = false
		(
			UI
			. copy(
				body,
				"This browser connects to the host above. Use the same browser and address to keep your profile.",
				18
			)
		)
	else:
		UI.button(
			host_row,
			"Import host certificate",
			preload("res://network/host_certificate.gd").choose.bind(self, endpoint),
			218,
			false,
			48,
			16
		)
		(
			UI
			. copy(
				body,
				"Hosting on this PC? Start the Compose stack first. Friends can use the host’s HTTPS address.",
				18
			)
		)
	UI.space(body)
	submit = UI.button(body, "Enter the Hall    →", _connect_host, 0, true, 68, 24)
	endpoint.text_submitted.connect(func(_s): _connect_host())
	player.text_submitted.connect(func(_s): _connect_host())
	if player.text.is_empty():
		player.grab_focus()


func _connect_host() -> void:
	if submit.disabled:
		return
	if player.text.strip_edges().is_empty():
		Session.problem.emit("Choose a player name first.")
		return
	Settings.player_name = player.text.strip_edges()
	Settings.server = endpoint.text.strip_edges().trim_suffix("/")
	submit.disabled = true
	submit.text = "Connecting…"
	if await Login.authenticate():
		if await Sync.save():
			Settings.save()
			Nav.go("hall")
			return
	submit.disabled = false
	submit.text = "Enter the Hall    →"
