extends Control
const ProfileSync = preload("res://profile/profile_sync.gd")
var body: VBoxContainer
var message: LineEdit


func _ready() -> void:
	var v := UI.modal(self, "Messages   /   #" + Session.contact, 930, 710)
	(
		UI
		. copy(
			v,
			"Only you and this friend see the thread in the game. The game server stores messages. This view shows the last day.",
			17
		)
	)
	body = UI.scroll(v)
	var entry := UI.row(v)
	message = UI.field(entry, "Message", "", 180)
	UI.button(entry, "Send", send_message, 114, true)
	var bar := UI.row(v)
	UI.button(bar, "‹ Friends", Nav.show.bind("friends"))
	UI.button(bar, "Refresh", refresh)
	message.text_submitted.connect(func(_s): send_message())
	Session.profile_changed.connect(render)
	render()


func render() -> void:
	UI.clear(body)
	for note in Session.profile.Notes:
		if note.Tag == Session.contact:
			UI.copy(
				body,
				("You" if note.Self else note.Name) + "    " + note.Text,
				21,
				UI.MINT if note.Self else UI.CREAM
			)
	if body.get_child_count() == 0:
		UI.copy(body, "Start a conversation with your friend.")


func send_message() -> void:
	if await ProfileSync.request(
		{"Action": "message", "Tag": Session.contact, "Detail": message.text}
	):
		message.clear()


func refresh() -> void:
	await ProfileSync.request({"Action": "refresh"})
