extends Control
const Login = preload("res://network/password_sign_in.gd")
const PanelView = preload("res://hall/account_panel.gd")
var username: LineEdit
var password: LineEdit
var remember: CheckBox
var submit: Button
var register: Button


func _ready() -> void:
	var body := PanelView.create(self, "Sign in", 628)
	username = PanelView.field(body, "USERNAME", "Your username", 18)
	username.text = Session.pending_name
	password = PanelView.field(body, "PASSWORD", "Your password", 128, true)
	remember = CheckBox.new()
	remember.text = "Remember me"
	remember.add_theme_icon_override("unchecked", load("res://art/remember_off.svg"))
	remember.add_theme_icon_override("checked", load("res://art/remember_on.svg"))
	remember.add_theme_constant_override("h_separation", 12)
	remember.add_theme_font_override("font", UI.Fonts.body())
	remember.add_theme_color_override("font_color", UI.CREAM)
	remember.tooltip_text = "Stay signed in for 30 days on this device."
	remember.add_theme_font_size_override("font_size", 21)
	remember.custom_minimum_size.y = 48
	remember.button_pressed = not Settings.remember.is_empty()
	body.add_child(remember)
	UI.space(body)
	submit = UI.button(body, "Sign in    →", _submit, 0, true, 62, 23)
	register = UI.button(body, "Create account", Nav.go.bind("register"))
	username.text_submitted.connect(func(_s): password.grab_focus())
	password.text_submitted.connect(func(_s): _submit())
	if not Settings.remember.is_empty():
		_submit(true)
	elif username.text.is_empty():
		username.grab_focus()
	else:
		password.grab_focus()


func _submit(saved := false) -> void:
	if submit.disabled:
		return
	if not saved and (username.text.strip_edges().is_empty() or password.text.is_empty()):
		Session.problem.emit("Enter your username and password.")
		return
	submit.disabled = true
	register.disabled = true
	submit.text = "Signing in…"
	var ok := false
	if saved:
		ok = await Login.resume()
		if not ok:
			Settings.remember = ""
			Settings.save()
			remember.button_pressed = false
	else:
		ok = await Login.authenticate(username.text.strip_edges(), password.text, remember.button_pressed)
	if ok:
		Settings.save()
		if await preload("res://profile/profile_sync.gd").save():
			Nav.go("hall")
			return
	elif not Session.challenge.is_empty():
		Nav.go("activate")
		return
	submit.disabled = false
	register.disabled = false
	submit.text = "Sign in    →"
