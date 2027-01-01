extends RefCounted


static func request(fields: Dictionary) -> bool:
	var result := await Api.call_server("hall", fields)
	if not result.has("Profile"):
		return false
	Session.profile = result.Profile
	Session.catalog = result.Catalog
	Session.profile_changed.emit()
	return true


static func save() -> bool:
	return await request(
		{"Action": "save", "Name": Settings.player_name, "Settings": Settings.options}
	)
