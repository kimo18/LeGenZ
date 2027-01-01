extends Control
var list: VBoxContainer


func _ready() -> void:
	var body := UI.modal(self, "Career  /  Local season 01", 1020, 780)
	var row := UI.row(body)
	for section in ["Roles", "Mastery", "History", "Leaderboard"]:
		UI.button(row, section, render.bind(section))
	list = UI.scroll(body)
	render("Roles")


func render(section: String) -> void:
	UI.clear(list)
	var p := Session.profile
	var roles: Array = Session.catalog.Roles
	match section:
		"Roles":
			for role in 5:
				var h := UI.row(list, 20)
				var rank: Dictionary = p.Ranks[role]
				if rank.Games >= 5:
					var tier := mini(6, int(rank.Stars) / 15)
					if rank.Badge.begins_with("Grand Sage"):
						tier = 8
					elif rank.Badge.begins_with("Grandmaster"):
						tier = 7
					UI.texture(h, AtlasImages.cell("badges", 3, 3, tier), 92, 68)
				else:
					UI.slot(h, role, 0, 68)
				UI.label(h, roles[role], 23, UI.CREAM, true)
				UI.label(h, rank.Badge, 22, UI.GOLD, true)
				UI.label(h, "%d wins / %d games" % [rank.Wins, rank.Games], 18, UI.MUTED)
			(
				UI
				. copy(
					list,
					"Five placements per role. Then each ranked win adds one star, and each loss takes one away.",
					19
				)
			)
		"Mastery":
			for role in 5:
				for i in 3:
					var hero: String = Session.catalog.Champions[role][i]
					var h := UI.row(list, 18)
					UI.slot(h, role, i, 66)
					UI.label(h, hero, 23, UI.CREAM, true)
					var pts := int(p.Mastery.get(hero, 0))
					UI.label(h, str(pts) + " mastery", 20, UI.GOLD, true)
					UI.label(
						h,
						(
							"Title"
							if pts >= 3000
							else (
								"Banner" if pts >= 1500 else "Trim" if pts >= 500 else "Trim at 500"
							)
						),
						18,
						UI.MUTED
					)
		"History":
			if p.History.is_empty():
				UI.copy(list, "Finish a match to see your results here.")
			for game in p.History:
				var h := UI.row(list)
				UI.label(
					h, game.When + "   " + game.Mode + "   " + game.Champion, 19, UI.CREAM, true
				)
				UI.label(
					h,
					["Loss", "Draw", "Win"][int(game.Outcome) + 1] + "  +%d" % game.Mastery,
					20,
					UI.MINT
				)
				UI.button(h, "Report", report.bind(game.Match), 112)
		"Leaderboard":
			if p.Leaders.is_empty():
				UI.copy(
					list,
					"Complete five ranked games in one role to appear on this server's leaderboard."
				)
			for entry in p.Leaders:
				var h := UI.row(list)
				UI.label(h, roles[int(entry.Role)], 19, UI.MINT, true)
				UI.label(h, entry.Name, 20, UI.CREAM, true)
				UI.label(h, entry.Badge, 20, UI.GOLD, true)


func report(id: String) -> void:
	Session.report_id = id
	Nav.show("report")
