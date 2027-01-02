extends RefCounted

# Set this to an HTTPS origin to ship a standalone, GitHub-free client.
const PERMANENT_ORIGIN := ""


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
	if "--local" in OS.get_cmdline_user_args():
		return "http://127.0.0.1:8080"
	return PERMANENT_ORIGIN.trim_suffix("/")


static func resolve() -> bool:
	if not Settings.use_discovery:
		return valid(Settings.server)
	var discovery := load("res://network/discovery/github_discovery.gd")
	var address: String = await discovery.fetch(Api)
	if address.is_empty():
		Session.problem.emit("Could not verify the game server. Check your connection and retry.")
		return false
	Settings.server = address
	return true
