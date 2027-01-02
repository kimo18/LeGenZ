extends Control
const Account = preload("res://network/account_request.gd")
var code: LineEdit
var submit: Button
var resend: Button
var back: Button


func _ready() -> void:
	var panel := preload("res://hall/account_panel.gd")
	var body := panel.create(self, "Check your email", 660)
	UI.copy(body, "Enter the six-digit code for %s. It expires in 10 minutes." % Session.pending_name, 21, UI.CREAM)
	UI.label(body, "Playtest • Ask the host for your inbox code.", 18, UI.GOLD)
	code = panel.field(body, "ACTIVATION CODE", "000000", 6)
	code.virtual_keyboard_type = LineEdit.KEYBOARD_TYPE_NUMBER
	code.alignment = HORIZONTAL_ALIGNMENT_CENTER
	UI.copy(body, "Your username is reserved for 24 hours. Sign in to return here before it expires.", 18)
	UI.space(body)
	submit = UI.button(body, "Activate account", _verify, 0, true, 60, 22)
	resend = UI.button(body, "Resend code", _resend)
	back = UI.button(body, "Back to sign in", _back)
	code.text_submitted.connect(func(_s): _verify())
	code.grab_focus()


func _busy(value: bool) -> void:
	submit.disabled = value
	resend.disabled = value
	back.disabled = value


func _verify() -> void:
	if submit.disabled:
		return
	if code.text.length() != 6 or not code.text.is_valid_int():
		Session.problem.emit("Enter the six digits from your latest email.")
		return
	_busy(true)
	var result := await Account.send("verify", {"challenge": Session.challenge, "code": code.text})
	if result.get("activated", false):
		_back()
		Session.problem.emit("Account activated. Sign in to enter the Hall.")
		return
	_busy(false)


func _resend() -> void:
	_busy(true)
	var result := await Account.send("resend", {"challenge": Session.challenge})
	if result.has("challenge"):
		Session.challenge = result.challenge
		code.clear()
		Session.problem.emit("New code sent. Only the latest code will work.")
	_busy(false)


func _back() -> void:
	Session.challenge = ""
	Nav.go("welcome")
