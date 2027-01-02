extends RefCounted


static func enter(
	action: String, mode: String, code: String, seat: int, quick := false, short_game := false
) -> bool:
	var reply := await Api.call_server(
		"room",
		{
			"Action": action,
			"Mode": mode,
			"Code": code,
			"Seat": seat,
			"Quick": quick,
			"Short": short_game
		}
	)
	if not reply.has("Match"):
		return false
	Party.reset()
	Session.ticket = reply
	Session.state = {}
	Session.target = maxi(0, int(reply.Seat)) % 5
	if action != "watch":
		Settings.pending_code = reply.Code
		Settings.pending_seat = int(reply.Seat)
		Settings.save()
	Live.open()
	return true
