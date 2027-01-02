extends RefCounted
const SignedAddress = preload("res://network/discovery/signed_address.gd")
const SOURCE := "https://raw.githubusercontent.com/kimo18/LeGenZ/server-discovery/server.json"


static func fetch(parent: Node) -> String:
	var req := HTTPRequest.new()
	parent.add_child(req)
	req.timeout = 10.0
	req.max_redirects = 0
	req.body_size_limit = 4096
	var stamp := int(Time.get_unix_time_from_system())
	var headers := PackedStringArray(["Cache-Control: no-cache", "Accept: application/json"])
	if req.request(SOURCE + "?check=" + str(stamp), headers) != OK:
		req.queue_free()
		return ""
	var result: Array = await req.request_completed
	req.queue_free()
	if result[0] != HTTPRequest.RESULT_SUCCESS or result[1] != 200:
		return ""
	var record: Variant = JSON.parse_string(result[3].get_string_from_utf8())
	return SignedAddress.verify(record, int(Time.get_unix_time_from_system()))
