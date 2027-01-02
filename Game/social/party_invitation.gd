extends RefCounted


static func invite(tag: String) -> void:
	if (
		Session.state.get("Phase", "") != "Lobby"
		or Session.state.Mode != "Private"
	):
		Session.problem.emit("Open a custom lobby to invite a friend.")
		return
	if await preload("res://profile/profile_sync.gd").request(
		{"Action": "invite", "Tag": tag, "Code": Session.state.Code}
	):
		Session.problem.emit("Room invitation sent.")
