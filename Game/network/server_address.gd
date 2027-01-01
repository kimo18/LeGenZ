extends RefCounted


static func valid(address: String) -> bool:
	var re := RegEx.new()
	re.compile("^https?://([a-zA-Z0-9.-]+)(:[0-9]{1,5})?$")
	var found := re.search(address)
	if found == null:
		return false
	return address.begins_with("https://") or found.get_string(1) in ["localhost", "127.0.0.1"]


static func cert_path(address: String) -> String:
	return "user://host-" + address.sha256_text() + ".crt"


static func tls() -> TLSOptions:
	var path := cert_path(Settings.server)
	if FileAccess.file_exists(path):
		var certificate := X509Certificate.new()
		if certificate.load(path) == OK:
			return TLSOptions.client(certificate)
	return TLSOptions.client()
