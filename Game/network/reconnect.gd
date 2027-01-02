extends Control
const Admission = preload("res://network/room_admission.gd")
var retry: Button


func _ready() -> void:
	UI.back(self, "temple", 0.55)
	var body := UI.panel(self, 350, 245, 740, 410, UI.GOLD, 32)
	UI.label(body, "Return to your seat", 40, UI.CREAM, false, true)
	(
		UI
		. copy(
			body,
			"The room clock keeps running. Your seat is held for 90 seconds. After that, return to the Hall.",
			23
		)
	)
	UI.space(body)
	retry = UI.button(body, "Reconnect   " + Settings.pending_code, _retry, 0, true, 62)
	retry.disabled = Settings.pending_code.is_empty()
	UI.button(body, "Return to Hall", Nav.return_home)


func _retry() -> void:
	retry.disabled = true
	var login := preload("res://network/device_sign_in.gd")
	if Settings.use_discovery and not await login.authenticate():
		retry.disabled = false
		return
	if not await Admission.enter("resume", "", Settings.pending_code, Settings.pending_seat):
		retry.disabled = false
