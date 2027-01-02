extends RefCounted


static func create(screen: Control, title: String, height: int) -> VBoxContainer:
	UI.back(screen, "hall", 0.17)
	var body := UI.panel(screen, 64, (900 - height) / 2.0, 550, height, UI.GOLD, 34, Color("0d0e1df5"))
	var brand := UI.row(body, 16)
	UI.texture(brand, load("res://art/crest.svg"), 54, 54)
	UI.label(brand, "LeGenZ", 40, UI.GOLD, false, true)
	UI.rule(body)
	UI.label(body, title, 40, UI.CREAM, false, true)
	return body


static func field(body: Control, title: String, hint: String, limit: int, secret := false) -> LineEdit:
	var group := UI.col(body, 5)
	UI.label(group, title, 16, UI.MINT)
	var edit := UI.field(group, hint, "", limit)
	edit.secret = secret
	edit.select_all_on_focus = true
	if secret:
		edit.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_PASSWORD
	return edit
