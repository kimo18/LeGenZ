extends Node
const Address = preload("res://network/server_address.gd")


func post(route: String, payload: Dictionary, authentication: String) -> Dictionary:
	if not Address.valid(Settings.server):
		Session.problem.emit("Use http://127.0.0.1:8080 or your host’s HTTPS address.")
		return {}
	var req := HTTPRequest.new()
	add_child(req)
	# Browsers already decompress HTTP responses before Godot can read them.
	req.accept_gzip = not OS.has_feature("web")
	req.timeout = 8.0
	req.max_redirects = 0
	if Settings.server.begins_with("https:") and not OS.has_feature("web"):
		req.set_tls_options(Address.tls())
	var headers := PackedStringArray(
		[
			"Content-Type: application/json",
			"Accept: application/json",
			"Authorization: " + authentication
		]
	)
	var error := req.request(
		Settings.server + route, headers, HTTPClient.METHOD_POST, JSON.stringify(payload)
	)
	if error != OK:
		req.queue_free()
		Session.problem.emit("Check the local host address.")
		return {}
	var result: Array = await req.request_completed
	req.queue_free()
	var body: Variant = (
		JSON.parse_string(result[3].get_string_from_utf8()) if result[3].size() > 0 else null
	)
	if result[0] != HTTPRequest.RESULT_SUCCESS or result[1] != 200 or not body is Dictionary:
		var message := "Host unavailable. Start Docker Compose or check the address and certificate."
		if body is Dictionary:
			message = str(body.get("message", body.get("error", message)))
		Session.problem.emit(message)
		return {}
	return body


func call_server(endpoint: String, payload: Dictionary) -> Dictionary:
	return await post("/v2/rpc/" + endpoint + "?unwrap=true", payload, "Bearer " + Session.token)
