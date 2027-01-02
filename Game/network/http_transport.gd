extends Node
const Address = preload("res://network/server_address.gd")


func post(route: String, payload: Dictionary, authentication: String) -> Dictionary:
	if not Address.valid(Settings.server):
		Session.problem.emit("Could not find the game server. Please sign in again.")
		return {}
	var req := HTTPRequest.new()
	add_child(req)
	# Browsers already decompress HTTP responses before Godot can read them.
	req.accept_gzip = not OS.has_feature("web")
	req.timeout = 30.0 if route in ["/account/register", "/account/resend"] else 15.0
	req.max_redirects = 0
	var headers := PackedStringArray(
		[
			"Content-Type: application/json",
			"Accept: application/json"
		]
	)
	if not authentication.is_empty():
		headers.append("Authorization: " + authentication)
	var error := req.request(
		Settings.server + route, headers, HTTPClient.METHOD_POST, JSON.stringify(payload)
	)
	if error != OK:
		req.queue_free()
		Session.problem.emit("Connection failed. Please retry.")
		return {}
	var result: Array = await req.request_completed
	req.queue_free()
	var body: Variant = (
		JSON.parse_string(result[3].get_string_from_utf8()) if result[3].size() > 0 else null
	)
	if result[0] != HTTPRequest.RESULT_SUCCESS or result[1] != 200 or not body is Dictionary:
		var message := "Cannot reach LeGenZ. Check your connection and sign in again."
		if body is Dictionary:
			message = str(body.get("message", body.get("error", message)))
		Session.problem.emit(message)
		return {}
	return body


func call_server(endpoint: String, payload: Dictionary) -> Dictionary:
	return await post("/v2/rpc/" + endpoint + "?unwrap=true", payload, "Bearer " + Session.token)
