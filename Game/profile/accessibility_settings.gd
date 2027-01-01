extends Control
const OPTIONS := {
	"Motion": "Motion and screen fades",
	"Large": "Larger interface text",
	"Left": "Left-handed action rail",
	"Sound": "Tower and timer sounds",
	"Vibrate": "Vibrate for the five-second warning",
	"Captions": "Show action captions"
}


func _ready() -> void:
	var body := UI.modal(self, "Settings", 820, 690)
	for key in OPTIONS:
		var b := CheckButton.new()
		b.text = OPTIONS[key]
		b.button_pressed = Settings.options[key]
		b.add_theme_font_size_override("font_size", 22)
		b.custom_minimum_size.y = 54
		b.toggled.connect(_toggle.bind(key))
		body.add_child(b)
	(
		UI
		. copy(
			body,
			"Text size and rail position apply on the next screen. The host clock keeps running during a match.",
			18
		)
	)
	UI.space(body)
	UI.button(body, "Save settings", _save, 0, true)


func _toggle(on: bool, key: String) -> void:
	Settings.options[key] = on
	if key == "Sound" and not on:
		MatchAudio.silence()


func _save() -> void:
	Settings.save()
	if not Session.token.is_empty():
		preload("res://profile/profile_sync.gd").save()
	Nav.dismiss()
