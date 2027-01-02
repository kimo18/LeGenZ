extends Node
signal updated
var data := {}
var busy := false
var next_poll := 0
var joining := false


func _process(_delta: float) -> void:
	if Nav.current not in ["hall", "setup"] or Session.token.is_empty():
		return
	if not busy and not joining and Live.socket == null and Time.get_ticks_msec() >= next_poll:
		request("poll")


func request(action: String, tag := "", pool := "") -> void:
	if busy and action == "poll":
		return
	var token := Session.token
	while busy:
		await get_tree().process_frame
	if token != Session.token or joining or Nav.current not in ["hall", "setup"]:
		return
	busy = true
	var result := await Api.call_server("party", {"Action":action, "Tag":tag, "Pool":pool})
	busy = false
	next_poll = Time.get_ticks_msec() + (1800 if searching() else 4500)
	if token != Session.token or Nav.current not in ["hall", "setup"] or Live.socket != null:
		return
	if result.get("Assigned", false):
		joining = true
		data = {}
		Nav.dismiss()
		updated.emit()
		var ok := await preload("res://network/room_admission.gd").enter("collect", "Ranked", "", 0)
		joining = false
		if not ok:
			next_poll = Time.get_ticks_msec() + 2000
		return
	if result.has("Members"):
		var previous := data
		data = result
		if Session.profile.get("Friends", []) != result.Friends:
			Session.profile.Friends = result.Friends
			Session.profile_changed.emit()
		if previous != data:
			updated.emit()
		if action == "invite":
			Session.problem.emit("Party invitation sent.")
	elif action == "leave":
		reset()
		updated.emit()


func searching() -> bool:
	return not str(data.get("Pool", "")).is_empty()


func reset() -> void:
	data = {}
	next_poll = 0


func can_invite(friend: Dictionary) -> bool:
	if not friend.Online or searching() or not data.get("Leader", true):
		return false
	var members: Array = data.get("Members", [])
	for member in members:
		if member.get("Tag", "") == friend.Tag or member.Name == friend.Name:
			return false
	return members.size() < 5


func portrait(member: Dictionary) -> int:
	if member.Name == Settings.player_name:
		return Session.chosen_seat % 5
	return abs(member.Name.hash()) % 5
