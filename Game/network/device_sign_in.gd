extends RefCounted


static func authenticate() -> bool:
	if not await preload("res://network/server_address.gd").resolve():
		return false
	var auth := "Basic " + Marshalls.utf8_to_base64("legenz-local:")
	var public_client := not OS.has_feature("web") and Settings.server.begins_with("https://")
	var scope := "kimo18/LeGenZ/public-v1" if public_client else Settings.server
	var id := (scope + "|" + Settings.device).sha256_text()
	var reply := await Api.post("/v2/account/authenticate/device?create=true", {"id": id}, auth)
	if not reply.has("token"):
		return false
	Session.token = reply.token
	return true
