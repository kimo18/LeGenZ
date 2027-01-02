extends SceneTree
const Signature = preload("res://network/discovery/signed_address.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() != 1 or not FileAccess.file_exists(args[0]):
		push_error("Supply a signed server.json fixture after --")
		quit(1)
		return
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var now := int(data.expires) - 600
	var accepted: bool = Signature.verify(data, now) == data.url
	var refused := Signature.verify(data, int(data.expires)).is_empty()
	for field in ["url", "signature", "expires", "version"]:
		var changed := data.duplicate()
		match field:
			"url":
				changed.url = "https://another-playtest.trycloudflare.com"
			"signature":
				changed.signature = "A".repeat(512)
			"expires":
				changed.expires += 5
			"version":
				changed.version = 2
		refused = refused and Signature.verify(changed, now).is_empty()
	if not accepted or not refused:
		push_error("Address validation failed")
		quit(1)
		return
	print("DISCOVERY PASS")
	quit()
