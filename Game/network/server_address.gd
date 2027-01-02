extends RefCounted


static func valid(address: String) -> bool:
	var re := RegEx.new()
	re.compile("^https?://([a-zA-Z0-9.-]+)(:[0-9]{1,5})?$")
	var found := re.search(address)
	if found == null:
		return false
	return address.begins_with("https://") or found.get_string(1) in ["localhost", "127.0.0.1"]


static func origin() -> String:
	if OS.has_feature("web"):
		return str(JavaScriptBridge.get_interface("window").location.origin)
	const LINK := "res://network/playtest_url.txt"
	if FileAccess.file_exists(LINK):
		var url := FileAccess.get_file_as_string(LINK).strip_edges().trim_suffix("/")
		return url if url.begins_with("https://") and valid(url) else ""
	return "http://127.0.0.1:8080"
