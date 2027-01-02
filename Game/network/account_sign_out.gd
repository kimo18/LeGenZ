extends RefCounted


static func sign_out() -> void:
	var saved := Settings.remember
	Api.call_server("party", {"Action":"leave"})
	Party.reset()
	Settings.remember = ""
	Settings.player_name = ""
	Settings.pending_code = ""
	Settings.save()
	Live.leave()
	Session.token = ""
	Session.profile = {}
	Session.ticket = {}
	Session.state = {}
	Session.contact = ""
	Session.cup_code = ""
	Session.chosen_code = ""
	Nav.go("welcome")
	if not saved.is_empty():
		await Api.post("/account/logout", {"remember": saved}, "")
