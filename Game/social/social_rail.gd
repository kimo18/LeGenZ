extends Control
var list: VBoxContainer
var party: VBoxContainer
var count: Label


func _ready() -> void:
	var body := UI.panel(self, 0, 0, 336, 900, UI.BORDER, 18, Color("0d0e1cfb"))
	var me := UI.row(body, 13)
	UI.slot(me, Session.chosen_seat % 5, 0, 66)
	var identity := UI.col(me, 3)
	UI.expand(identity)
	UI.label(identity, Settings.player_name, 24, UI.CREAM, true, true)
	var tag := UI.button(identity, Session.profile.Tag, _copy, 0, false, 36, 16)
	tag.tooltip_text = "Copy your friend tag"
	UI.rule(body)
	party = UI.col(body, 7)
	UI.rule(body)
	var bar := UI.row(body)
	count = UI.label(bar, "SOCIAL", 17, UI.MINT, true)
	UI.button(bar, "+ Friends", Nav.show.bind("friends"), 122, false, 44, 17)
	list = UI.scroll(body)
	UI.rule(body)
	var bottom := UI.row(body)
	UI.button(bottom, "Settings", Nav.show.bind("settings"), 0, false, 48, 17)
	UI.button(bottom, "Sign out", preload("res://network/account_sign_out.gd").sign_out, 0, false, 48, 17)
	Session.profile_changed.connect(render)
	Party.updated.connect(render)
	render()


func _copy() -> void:
	DisplayServer.clipboard_set(Session.profile.Tag)
	Session.problem.emit("Friend tag copied.")


func render() -> void:
	UI.clear(party)
	UI.clear(list)
	var members: Array = Party.data.get("Members", [{"Name": Settings.player_name}])
	var top := UI.row(party)
	UI.label(top, "PARTY   %d / 5" % members.size(), 17, UI.GOLD, true)
	if members.size() > 1:
		UI.button(top, "Leave", Party.request.bind("leave"), 85, false, 36, 16)
	var slots := UI.row(party, 7)
	for i in 5:
		if i < members.size():
			var face := UI.slot(slots, Party.portrait(members[i]), 0, 51)
			face.tooltip_text = members[i].Name
			face.mouse_filter = Control.MOUSE_FILTER_STOP
		else:
			var add := UI.button(slots, "+", Nav.show.bind("friends"), 51, false, 51, 24)
			add.tooltip_text = "Invite a friend"
			add.disabled = Party.searching() or not Party.data.get("Leader", true)
	if members.size() > 1:
		for i in members.size():
			UI.label(party, ("Leader   " if i == 0 else "   •   ") + members[i].Name, 16, UI.GOLD if i == 0 else UI.CREAM, true)
	if Party.searching():
		UI.button(party, "Searching…   •   Cancel", Party.request.bind("cancel"), 0, true, 44, 17)
	for invite in Party.data.get("Invitations", []):
		UI.label(list, invite.Name + " invited you", 17, UI.GOLD, true)
		var options := UI.row(list)
		UI.button(options, "Join party", Party.request.bind("accept", invite.Tag), 0, true, 42, 16)
		UI.button(options, "Decline", Party.request.bind("decline", invite.Tag), 0, false, 42, 16)
	var online := []
	var offline := []
	var requests := []
	var sent := 0
	for f in Session.profile.Friends:
		match int(f.State):
			0:
				if f.Online:
					online.append(f)
				else:
					offline.append(f)
			1:
				sent += 1
			2:
				requests.append(f)
	count.text = "SOCIAL   %d / %d" % [online.size(), online.size() + offline.size()]
	UI.button(list, "Friend requests    %d" % requests.size(), Nav.show.bind("friends"), 0, requests.size() > 0, 44, 17)
	for f in requests:
		var row := UI.row(list)
		UI.label(row, f.Name, 16, UI.CREAM, true)
		UI.button(row, "Accept", preload("res://social/friend_request.gd").send.bind(f.Tag), 84, true, 38, 15)
		UI.button(row, "×", preload("res://social/friend_removal.gd").remove.bind(f.Tag), 39, false, 38, 17).tooltip_text = "Decline"
	if sent > 0:
		UI.label(list, "%d pending requests sent" % sent, 16, UI.MUTED)
	_group("ONLINE", online, UI.MINT)
	_group("OFFLINE", offline, UI.MUTED)
	if online.is_empty() and offline.is_empty():
		UI.copy(list, "Add friends by username or tag to form your party.", 17)


func _group(title: String, people: Array, color: Color) -> void:
	UI.label(list, "%s   •   %d" % [title, people.size()], 16, color)
	for f in people:
		var row := UI.row(list, 5)
		var chat := UI.button(row, "●  " + f.Name, _chat.bind(f.Tag), 0, false, 44, 16)
		chat.alignment = HORIZONTAL_ALIGNMENT_LEFT
		chat.add_theme_color_override("font_color", color)
		chat.tooltip_text = "Message " + f.Name
		if Party.can_invite(f):
			var invite := UI.button(row, "+", Party.request.bind("invite", f.Tag), 44, false, 44)
			invite.tooltip_text = "Invite to party"


func _chat(tag: String) -> void:
	Session.contact = tag
	Nav.show("messages")
	preload("res://profile/profile_sync.gd").request({"Action":"refresh"})
