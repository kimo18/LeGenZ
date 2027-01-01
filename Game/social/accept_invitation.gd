extends RefCounted


static func accept(code: String) -> void:
	Session.chosen_code = code
	Session.chosen_mode = "Join"
	Nav.go("setup")
