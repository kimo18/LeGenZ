extends RefCounted


static func enter(cup_code: String) -> void:
	var ticket := await preload("res://tournament/cup_registration.gd").call_cup(
		"play", cup_code, 0, 0
	)
	if not ticket.has("Match"):
		return
	Session.ticket = ticket
	Session.state = {}
	Session.chosen_seat = int(ticket.Seat)
	Settings.pending_code = ticket.Code
	Settings.pending_seat = int(ticket.Seat)
	Settings.save()
	Live.open()
