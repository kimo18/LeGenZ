extends Node
# Slow end-to-end test. The target is intentionally a separate loopback stack.
const Admission = preload("res://network/room_admission.gd")
const ProfileSync = preload("res://profile/profile_sync.gd")
const Login = preload("res://network/password_sign_in.gd")
var phase := ""
var answer_id := ""
var purchased := false
var reconnecting := false
var rejoined := false
var locked_id := ""
var room_code := ""
var result_pending := false
var start_ticks := 0


func _ready() -> void:
	if not "--profile=complete_practice" in OS.get_cmdline_user_args():
		fail("Use -- --profile=complete_practice on a disposable stack.")
		return
	Settings.use_discovery = false
	Settings.server = "http://127.0.0.1:18080"
	Settings.player_name = "PracticeCheck"
	Settings.options.Sound = false
	Settings.options.Motion = false
	start_ticks = Time.get_ticks_msec()
	Session.problem.connect(fail)
	if not await Login.authenticate("WireCheck", "WireCheck-Test-123") or not await ProfileSync.save():
		fail("Login failed")
		return
	add_child(preload("res://main.tscn").instantiate())
	Session.changed.connect(read_state)
	if not await Admission.enter("create", "Practice", "", 2, true, true):
		fail("Room admission failed")
		return
	room_code = Session.ticket.Code


func _process(_delta: float) -> void:
	if start_ticks > 0 and Time.get_ticks_msec() - start_ticks > 2140000:
		fail("The match did not settle in time")


func read_state() -> void:
	if reconnecting or result_pending:
		return
	var s := Session.state
	if s.Slot != 2 or s.Code != room_code:
		fail("Seat changed")
		return
	if not locked_id.is_empty() and not rejoined:
		if s.Question != locked_id or not s.Locked:
			fail("The accepted answer was lost during reconnect")
			return
		rejoined = true
		print("REJOIN PASS")
	if s.Phase != phase:
		phase = s.Phase
		print("PHASE ", phase, " elapsed ", int(s.Clock / 1000), " HP ", s.HP)
		match phase:
			"Lobby":
				Live.send("start")
			"Seats", "Bans", "Picks":
				Live.send("skip")
			"Loadout":
				Live.send("buy", 0)
			"Farm", "Plan":
				Live.send("practice_skip")
			"Results":
				result_pending = true
				verify_history()
				return
	if phase == "Loadout" and not purchased and s.Gold == 100 and s.Items.has(0.0):
		purchased = true
		Live.send("skip")
	elif phase in ["Event", "Duel"]:
		if s.Locked and locked_id.is_empty() and s.Time > 4000 and phase == "Duel":
			locked_id = s.Question
			reconnect()
			return
		if not s.CanAct or s.Locked or s.Card == null or s.Question == answer_id:
			return
		var card: Dictionary = s.Card
		answer_id = s.Question
		if card.Kind in ["choice", "multiple", "order", "sequence"] and card.Options != null:
			var picks: Array = []
			for i in card.Options.size():
				if not str(card.Options[i]).is_empty():
					picks.append(i)
				if picks.size() >= int(card.Count):
					break
			if picks.size() == int(card.Count):
				Live.send("answer", 0, 0, {"Picks": picks})
		elif card.Kind == "number":
			Live.send("answer", 0, 0, {"Text": "100"})
		elif card.Kind == "text":
			Live.send("answer", 0, 0, {"Text": "Egypt, Morocco, Kenya"})


func reconnect() -> void:
	reconnecting = true
	Live.leave()
	await get_tree().create_timer(1.0).timeout
	if not await Admission.enter("resume", "Practice", room_code, 2):
		fail("Could not rejoin")
	reconnecting = false


func verify_history() -> void:
	var id: String = Session.ticket.Match
	for attempt in 10:
		await get_tree().create_timer(1.0).timeout
		if not await ProfileSync.request({"Action": "refresh"}):
			fail("History failed")
			return
		for record in Session.profile.History:
			if record.Match == id:
				if (
					record.Mode != "Practice"
					or record.Mastery != 0
					or not rejoined
					or not purchased
				):
					fail("Incorrect practice result")
					return
				print("COMPLETE PRACTICE PASS")
				Live.leave()
				get_tree().quit()
				return
	fail("Missing practice receipt")


func fail(message: String) -> void:
	push_error(message)
	get_tree().quit(1)
