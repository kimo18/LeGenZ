extends Control
const Request = preload("res://social/friend_request.gd")
const Remove = preload("res://social/friend_removal.gd")
const Invite = preload("res://social/party_invitation.gd")
const Accept = preload("res://social/accept_invitation.gd")
const ProfileSync = preload("res://profile/profile_sync.gd")
var entries: VBoxContainer
var tag: LineEdit


func _ready() -> void:
	var v := UI.modal(self, "Friends & invitations")
	var bar := UI.row(v)
	UI.label(bar, "YOUR TAG   " + Session.profile.Tag, 22, UI.MINT, true)
	UI.button(bar, "Copy tag", func(): DisplayServer.clipboard_set(Session.profile.Tag), 130)
	UI.button(bar, "Refresh", refresh, 124)
	var input := UI.row(v)
	tag = UI.field(input, "Friend tag (XXXX#XX) or username", "", 18)
	UI.button(input, "Add friend", add_friend, 168, true)
	entries = UI.scroll(v)
	Session.profile_changed.connect(render)
	Party.updated.connect(render)
	render()
	refresh()


func refresh() -> void:
	await ProfileSync.request({"Action": "refresh"})


func add_friend() -> void:
	await Request.send(tag.text)


func render() -> void:
	UI.clear(entries)
	var profile := Session.profile
	if Nav.current in ["hall", "setup"]:
		for i in profile.Invites:
			var line := UI.row(entries)
			UI.label(line, i.Name + " invites you to " + i.Code, 21, UI.GOLD, true)
			UI.button(line, "Choose seat", Accept.accept.bind(i.Code), 160, true)
	if profile.Friends.is_empty():
		(
			UI
			. copy(
				entries,
				"Share your tag or enter a username above. Invite online friends to your party here."
			)
		)
	for friend in profile.Friends:
		var row := UI.row(entries)
		UI.label(row, friend.Name + "   " + friend.Tag, 20, UI.CREAM, true)
		match int(friend.State):
			0:
				if Nav.current == "lobby":
					UI.button(row, "Invite", Invite.invite.bind(friend.Tag), 128, true)
				else:
					if Party.can_invite(friend):
						UI.button(row, "Invite", Party.request.bind("invite", friend.Tag), 104, true, 50, 17)
					else:
						UI.label(row, "Online" if friend.Online else "Offline", 16, UI.MUTED)
				UI.button(row, "Message", open_thread.bind(friend.Tag), 114, false, 52, 17)
			1:
				UI.label(row, "Sent", 18, UI.MUTED)
			2:
				UI.button(row, "Accept", Request.send.bind(friend.Tag), 128, true)
		if int(friend.State) != 3:
			UI.button(
				row,
				"Block",
				preload("res://social/friend_block.gd").block.bind(friend.Tag),
				84,
				false,
				52,
				16
			)
		UI.button(
			row,
			"Unblock" if int(friend.State) == 3 else "Remove",
			Remove.remove.bind(friend.Tag),
			100,
			false,
			52,
			16
		)


func open_thread(tag_value: String) -> void:
	Session.contact = tag_value
	Nav.show("messages")
