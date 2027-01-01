extends RefCounted


static func authenticate() -> bool:
	var auth := "Basic " + Marshalls.utf8_to_base64("legenz-local:")
	var id := (Settings.server + "|" + Settings.device).sha256_text()
	var reply := await Api.post("/v2/account/authenticate/device?create=true", {"id": id}, auth)
	if not reply.has("token"):
		return false
	Session.token = reply.token
	return true
