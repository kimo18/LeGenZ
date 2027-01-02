extends Node


func _ready() -> void:
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--url="):
			Settings.use_discovery = false
			Settings.server = arg.trim_prefix("--url=")
	if Settings.use_discovery or not Settings.server.begins_with("http://127.0.0.1:"):
		fail("Run on a disposable loopback stack.")
		return
	Session.problem.connect(fail)
	Session.changed.connect(_step)
	if not await preload("res://network/password_sign_in.gd").authenticate("WireCheck", "WireCheck-Test-123"):
		fail("auth")
		return
	if not await preload("res://profile/profile_sync.gd").save():
		fail("profile")
		return
	if not await preload("res://network/room_admission.gd").enter("create", "Practice", "", 2):
		fail("room")


func _step() -> void:
	var s := Session.state
	match s.Phase:
		"Lobby":
			Live.send("start")
		"Farm":
			if s.Locked:
				print("WIRE PASS")
				Live.leave()
				get_tree().quit()
			else:
				Live.send("answer", 0, 0, {"Picks": [0]})
		_:
			Live.send("skip")


func fail(reason: String) -> void:
	push_error(reason)
	get_tree().quit(1)
