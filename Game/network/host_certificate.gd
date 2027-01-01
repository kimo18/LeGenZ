extends RefCounted
const Address = preload("res://network/server_address.gd")


static func choose(parent: Control, field: LineEdit) -> void:
	var address := field.text.strip_edges().trim_suffix("/")
	if not address.begins_with("https://") or not Address.valid(address):
		Session.problem.emit("First enter your host's HTTPS address, including port 8443.")
		return
	var picker := FileDialog.new()
	picker.access = FileDialog.ACCESS_FILESYSTEM
	picker.file_mode = FileDialog.FILE_MODE_OPEN_FILE
	picker.filters = PackedStringArray(["*.crt,*.pem ; Public certificate"])
	picker.title = "Select the host's public CA certificate"
	parent.add_child(picker)
	picker.file_selected.connect(review.bind(address, parent))
	picker.close_requested.connect(picker.queue_free)
	picker.popup_centered_ratio(0.72)


static func review(path: String, address: String, parent: Control) -> void:
	var file := FileAccess.open(path, FileAccess.READ)
	if file == null or file.get_length() > 32768:
		Session.problem.emit("Select a public PEM certificate from the host.")
		return
	var pem := file.get_as_text()
	var cert := X509Certificate.new()
	if (
		"PRIVATE KEY" in pem
		or pem.count("BEGIN CERTIFICATE") != 1
		or cert.load_from_string(pem) != OK
	):
		Session.problem.emit("That file isn't a single public certificate.")
		return
	var dialog := ConfirmationDialog.new()
	parent.add_child(dialog)
	dialog.title = "Trust this host in LeGenZ?"
	var digest := FileAccess.get_sha256(path).to_upper()
	dialog.dialog_text = (
		"Check this SHA-256 fingerprint with the host before continuing.\n"
		+ address
		+ "\n"
		+ digest.substr(0, 32)
		+ "\n"
		+ digest.substr(32)
	)
	dialog.confirmed.connect(store.bind(cert, address))
	dialog.canceled.connect(dialog.queue_free)
	dialog.popup_centered(Vector2i(760, 320))


static func store(cert: X509Certificate, address: String) -> void:
	if cert.save(Address.cert_path(address)) == OK:
		Session.problem.emit("Certificate saved for " + address)
	else:
		Session.problem.emit("Could not save the certificate.")
