extends RefCounted
const ProfileSync = preload("res://profile/profile_sync.gd")


static func send(tag: String) -> void:
	if await ProfileSync.request({"Action": "add", "Tag": tag.strip_edges().trim_prefix("#")}):
		Session.problem.emit("Friend list updated.")
