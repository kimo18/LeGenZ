extends Node

var server := "http://127.0.0.1:8080"
var player_name := ""
var options := {
	"Motion": true, "Large": false, "Left": false, "Vibrate": true, "Sound": true, "Captions": true
}
var device := ""
var pending_code := ""
var pending_seat := 2
var profile_path := "user://player.cfg"


func _ready() -> void:
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--profile="):
			profile_path = "user://" + arg.trim_prefix("--profile=").validate_filename() + ".cfg"
	var config := ConfigFile.new()
	config.load(profile_path)
	server = config.get_value("profile", "server", server)
	if OS.has_feature("web"):
		server = str(JavaScriptBridge.get_interface("window").location.origin)
	player_name = config.get_value("profile", "name", "")
	device = config.get_value("profile", "device", "")
	pending_code = config.get_value("room", "code", "")
	pending_seat = int(config.get_value("room", "seat", 2))
	for k in options:
		options[k] = config.get_value("settings", k, options[k])
	if device.is_empty():
		device = Crypto.new().generate_random_bytes(32).hex_encode()
		save()


func save() -> void:
	var config := ConfigFile.new()
	config.set_value("profile", "server", server)
	config.set_value("profile", "name", player_name)
	config.set_value("profile", "device", device)
	config.set_value("room", "code", pending_code)
	config.set_value("room", "seat", pending_seat)
	for k in options:
		config.set_value("settings", k, options[k])
	config.save(profile_path)
