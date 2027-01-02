extends RefCounted
const Account = preload("res://network/account_request.gd")


static func authenticate(username: String, password: String, remember := false) -> bool:
	var result := await Account.send("login", {
		"username": username, "password": password, "remember": "yes" if remember else "no"
	})
	if result.has("challenge"):
		Session.challenge = result.challenge
		Session.pending_name = username
		return false
	if result.has("token"):
		Settings.remember = result.get("remember", "")
	return accept(result)


static func resume() -> bool:
	var result := await Account.send("resume", {"remember": Settings.remember})
	return accept(result)


static func accept(result: Dictionary) -> bool:
	if not result.has("token"):
		return false
	if Settings.player_name != result.username:
		Settings.pending_code = ""
	Settings.player_name = result.username
	Session.token = result.token
	Session.challenge = ""
	Session.pending_name = ""
	return true
