extends Control
const PanelView = preload("res://hall/account_panel.gd")
var email: LineEdit
var username: LineEdit
var password: LineEdit
var repeat: LineEdit
var submit: Button
var back: Button


func _ready() -> void:
	var body := PanelView.create(self, "Create account", 780)
	email = PanelView.field(body, "EMAIL", "you@example.com", 254)
	email.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_EMAIL_ADDRESS
	username = PanelView.field(body, "USERNAME", "3–18 letters, numbers or underscores", 18)
	password = PanelView.field(body, "PASSWORD", "At least 12 characters", 128, true)
	repeat = PanelView.field(body, "REPEAT PASSWORD", "Type your password again", 128, true)
	UI.space(body)
	submit = UI.button(body, "Send activation code    →", _submit, 0, true, 60, 22)
	back = UI.button(body, "Back to sign in", Nav.go.bind("welcome"))
	email.text_submitted.connect(func(_s): username.grab_focus())
	username.text_submitted.connect(func(_s): password.grab_focus())
	password.text_submitted.connect(func(_s): repeat.grab_focus())
	repeat.text_submitted.connect(func(_s): _submit())
	email.grab_focus()


func _submit() -> void:
	if submit.disabled:
		return
	if password.text != repeat.text:
		Session.problem.emit("Passwords do not match.")
		repeat.grab_focus()
		return
	var name_input := username.text.strip_edges()
	submit.disabled = true
	back.disabled = true
	submit.text = "Sending…"
	var result := await preload("res://network/account_request.gd").send("register", {
		"username": name_input, "email": email.text.strip_edges(), "password": password.text
	})
	if result.has("challenge"):
		Session.pending_name = name_input
		Session.challenge = result.challenge
		Nav.go("activate")
		return
	submit.disabled = false
	back.disabled = false
	submit.text = "Send activation code    →"
