extends Node
const Address = preload("res://network/server_address.gd")
var socket: WebSocketPeer
var joined := false
var opening := 0
var nonce := ""


func open() -> void:
	leave()
	nonce = Crypto.new().generate_random_bytes(10).hex_encode()
	socket = WebSocketPeer.new()
	var url := Settings.server.replace("https://", "wss://").replace("http://", "ws://")
	var tls := Address.tls() if url.begins_with("wss:") and not OS.has_feature("web") else null
	var err := socket.connect_to_url(
		url + "/ws?format=json&status=false&token=" + Session.token.uri_encode(), tls
	)
	opening = Time.get_ticks_msec()
	if err != OK:
		failed("Cannot connect to the match socket.")


func leave() -> void:
	if socket != null:
		socket.close()
	socket = null
	joined = false


func failed(reason: String) -> void:
	leave()
	if Session.state.get("Phase", "") != "Results":
		Session.problem.emit(reason)
		Nav.go("reconnect")


func _process(_delta: float) -> void:
	if socket == null:
		return
	socket.poll()
	if socket.get_ready_state() == WebSocketPeer.STATE_CLOSED:
		failed("Connection lost. Your seat is reserved for 90 seconds.")
		return
	if Time.get_ticks_msec() - opening > 10000 and Session.state.is_empty():
		failed("The host did not send a room snapshot.")
		return
	if socket.get_ready_state() != WebSocketPeer.STATE_OPEN:
		return
	if not joined:
		joined = true
		socket.send_text(
			JSON.stringify({"cid": "1", "match_join": {"match_id": Session.ticket.Match}})
		)
	while socket != null and socket.get_available_packet_count() > 0:
		var envelope: Variant = JSON.parse_string(socket.get_packet().get_string_from_utf8())
		if not envelope is Dictionary:
			continue
		if envelope.has("error"):
			failed(str(envelope.error.get("message", "Room closed.")))
			return
		if (
			envelope.has("match_data")
			and envelope.match_data.get("match_id", "") == Session.ticket.Match
		):
			var snapshot: Variant = JSON.parse_string(
				Marshalls.base64_to_raw(envelope.match_data.data).get_string_from_utf8()
			)
			if snapshot is Dictionary and snapshot.has("Phase"):
				Session.accept(snapshot)


func send(action: String, value := 0, target := 0, fields := {}) -> void:
	if socket == null or socket.get_ready_state() != WebSocketPeer.STATE_OPEN:
		return
	var command := {
		"ID": nonce + str(Time.get_ticks_usec()),
		"Action": action,
		"Value": value,
		"Target": target,
		"Question": Session.state.get("Question", "")
	}
	command.merge(fields, true)
	var data := Marshalls.utf8_to_base64(JSON.stringify(command))
	socket.send_text(
		JSON.stringify(
			{"match_data_send": {"match_id": Session.ticket.Match, "op_code": 1, "data": data}}
		)
	)
