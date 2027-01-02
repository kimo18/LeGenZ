extends Control
var details: LineEdit


func _ready() -> void:
	var panel := UI.modal(self, "Report a problem", 800, 400)
	UI.copy(
		panel, "Include the game, round and what happened. This report stays on your game server."
	)
	details = UI.field(panel, "Describe a question or player issue", "", 400)
	UI.button(panel, "Save report", submit, 0, true)


func submit() -> void:
	if await preload("res://profile/profile_sync.gd").request(
		{"Action": "report", "Match": Session.report_id, "Detail": details.text}
	):
		Nav.dismiss()
		Session.problem.emit("Saved for the game server.")
