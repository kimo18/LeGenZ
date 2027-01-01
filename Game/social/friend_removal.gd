extends RefCounted


static func remove(tag: String) -> void:
	await preload("res://profile/profile_sync.gd").request({"Action": "remove", "Tag": tag})
