extends RefCounted


static func send(action: String, data: Dictionary) -> Dictionary:
	if not await preload("res://network/server_address.gd").resolve():
		return {}
	return await Api.post("/account/" + action, data, "")
