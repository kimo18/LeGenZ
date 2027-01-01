extends RefCounted


static func block(tag: String) -> void:
	if await preload("res://profile/profile_sync.gd").request({"Action": "block", "Tag": tag}):
		Session.problem.emit("Blocked. Existing shared messages and invitations are cleared.")
