extends RefCounted


static func call_cup(action: String, code: String, team: int, role: int) -> Dictionary:
	return await Api.call_server(
		"cup", {"Action": action, "Code": code.strip_edges().to_upper(), "Team": team, "Role": role}
	)
