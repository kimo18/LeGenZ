extends Node
# The disposable compose stack seeds these two accounts in check_flow.ps1.
const BASE := "http://127.0.0.1:18080"
var guest := ""
var app: Control


func _ready() -> void:
	if "--profile=party_qa" not in OS.get_cmdline_user_args():
		get_tree().quit(1)
		return
	Settings.use_discovery = false
	Settings.server = BASE
	Settings.remember = ""
	Settings.options.Motion = false
	Session.problem.connect(func(message): print("Hall: ", message))
	app = load("res://main.tscn").instantiate()
	add_child(app)
	var second := await Api.post("/account/login", {"username":"TagCheck","password":"WireCheck-Test-123"}, "")
	guest = second.token
	await _guest("poll")
	app.active.username.text = "WireCheck"
	app.active.password.text = "WireCheck-Test-123"
	await app.active._submit()
	await Party.request("poll")
	var friend: Dictionary = Session.profile.Friends[0]
	if int(friend.State) == 2:
		await preload("res://social/friend_request.gd").send(friend.Tag)
	await Party.request("poll")
	if not Party.can_invite(Session.profile.Friends[0]):
		_fail("presence")
		return
	await Party.request("invite", friend.Tag)
	var pending := await _guest("poll")
	if pending.Invitations.size() != 1:
		_fail("no invitation")
		return
	await _guest("accept", Session.profile.Tag)
	await Party.request("poll")
	if Party.data.Members.size() != 2:
		_fail("join")
		return
	Nav.go("setup")
	var view: Node = app.active.setup.get_child(0)
	view.choose("Five")
	if not view.get_child(-1).disabled:
		_fail("duo accepted for five")
		return
	view.choose("SoloDuo")
	view.get_child(-1).pressed.emit()
	while Party.busy:
		await get_tree().process_frame
	if Party.data.Pool != "SoloDuo" or (await _guest("poll")).Pool != "SoloDuo":
		_fail("queue")
		return
	await Party.request("cancel")
	await _guest("leave")
	await Party.request("poll")
	if Party.searching() or Party.data.Members.size() != 1:
		_fail("cancel or leave")
		return
	await Party.request("leave")
	print("PARTY UI PASS")
	get_tree().quit()


func _guest(action: String, tag := "") -> Dictionary:
	return await Api.post("/v2/rpc/party?unwrap=true", {"Action":action,"Tag":tag}, "Bearer " + guest)


func _fail(reason: String) -> void:
	push_error(reason)
	get_tree().quit(1)
