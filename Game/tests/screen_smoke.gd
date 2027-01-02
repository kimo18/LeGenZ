extends Node
var captures := ""
var app: Control
var failures := 0
var frames := 0
var all_large := false


func _ready() -> void:
	var file := ""
	for arg in OS.get_cmdline_user_args():
		if arg.begins_with("--fixtures="):
			file = arg.trim_prefix("--fixtures=")
		if arg.begins_with("--captures="):
			captures = arg.trim_prefix("--captures=")
		if arg == "--large":
			all_large = true
	if not FileAccess.file_exists(file):
		push_error("Missing fixture file")
		get_tree().quit(1)
		return
	var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(file))
	Session.catalog = data.Catalog
	Settings.player_name = "Karim"
	Settings.remember = ""
	Session.pending_name = "Karim"
	Settings.options.Motion = false
	Settings.options.Large = all_large
	Settings.options.Left = all_large
	Session.profile = {
		"Tag": "ABCD#23",
		"Friends": [],
		"Invites": [],
		"Notes": [],
		"History": [],
		"Leaders": [],
		"Ranks": [],
		"Mastery": {}
	}
	for i in 5:
		Session.profile.Ranks.append(
			{"Badge": "Iron III • 0/5", "Wins": 0, "Games": 6, "Stars": 0, "Draws": 0}
		)
	app = load("res://main.tscn").instantiate()
	add_child(app)
	await check("welcome")
	for key in ["register", "activate", "hall", "setup"]:
		Nav.go(key)
		await check(key)
	Party.data = {"Members":[{"Name":"Karim"},{"Name":"Nora"}],"Leader":true,"Pool":"","Invitations":[]}
	Session.profile.Friends = [{"Name":"Nora","Tag":"ABCD#01","State":0,"Online":true},{"Name":"Theo","Tag":"ABCD#02","State":0,"Online":false},{"Name":"Iris","Tag":"ABCD#03","State":2,"Online":true}]
	Party.updated.emit()
	await check("social")
	app.active.setup.get_child(0).choose("Five")
	for test_name in ["Alina", "Leo", "Khaled"]:
		Party.data.Members.append({"Name":test_name})
	Party.data.Pool = "Five"
	Party.data.Waiting = 5
	Party.updated.emit()
	await check("full_party")
	Party.reset()
	Session.profile.Friends = []
	Party.updated.emit()
	app.active.select(2)
	await check("join_custom")
	app.active.select(1)
	app.active.quick.button_pressed = true
	app.active.short_game.button_pressed = true
	app.active.choose_role(1)
	app.active.choose_side(1)
	if not app.active.quick.button_pressed or not app.active.short_game.button_pressed:
		failures += 1
	await check("private")
	app.active.select(0)
	if not app.active.quick.disabled or not app.active.quick.button_pressed:
		failures += 1
	await check("practice_setup")
	var solo: Dictionary = data.Lobby.duplicate(true)
	solo.Mode = "Practice"
	solo.Seats[7] = null
	Session.accept(solo)
	await check("practice_lobby")
	Nav.go("setup")
	for key in [
		"messages",
		"cup",
		"champions",
		"relics",
		"settings",
		"profile",
		"book",
		"map",
		"exit",
		"report"
	]:
		Nav.show(key)
		await check(key)
		if key == "profile":
			for section in ["History", "Mastery", "Leaderboard"]:
				app.overlay.render(section)
				await check(section)
		Nav.dismiss()
	for key in ["Lobby", "Seats", "Bans", "Picks", "Loadout", "Farm", "Plan", "Duel"]:
		Session.accept(data[key])
		await check(key)
		if key == "Farm":
			for panel in ["shop", "powers", "board", "map", "ping"]:
				Nav.show(panel)
				await check(panel)
				Nav.dismiss()
	for key in data:
		if key.begins_with("game-") or key.begins_with("study-") or key.begins_with("team-"):
			Session.accept(data[key])
			await check(key)
			if key == "game-01-0":
				var controls = app.active.stage.view
				controls.choose(1)
				if controls.confirm.disabled or controls.selected != [1]:
					failures += 1
			if key == "game-10-1":
				var bid_answer = app.active.stage.view
				if bid_answer == null or not bid_answer.field is LineEdit:
					failures += 1
			if key == "game-sketch":
				var paper = app.active.stage.view.canvas
				paper.begin(paper.size * 0.42)
				paper.add_point(paper.size * 0.67)
				paper.finish()
				if paper.strokes.size() != 2 or app.active.stage.view.confirm.disabled:
					failures += 1
				paper.undo()
				if not paper.strokes.is_empty() or not app.active.stage.view.confirm.disabled:
					failures += 1
			if key == "game-12-0":
				var maze = app.active.stage.view
				maze.step(24)
				if maze.selected != [0]:
					failures += 1
	Session.accept(data.Results)
	await check("Results")
	Nav.show("awards")
	await check("awards")
	Nav.dismiss()
	MatchAudio.silence()
	# Give the audio mixer a buffer to release playbacks before quitting.
	await get_tree().create_timer(0.15).timeout
	print(
		"SCREEN PASS " if failures == 0 else "SCREEN FAIL ",
		frames,
		" frames; ",
		failures,
		" bounds violations"
	)
	get_tree().quit(1 if failures else 0)


func check(key: String) -> void:
	frames += 1
	for i in 3:
		await get_tree().process_frame
	for current in [app.active, app.overlay]:
		if is_instance_valid(current):
			bounds(current, key)
	if (
		captures != ""
		and (
			key
			in [
				"welcome",
				"register",
				"activate",
				"hall",
				"setup",
				"private",
				"practice_setup",
				"join_custom",
				"social",
				"full_party",
				"Lobby",
				"Bans",
				"Loadout",
				"Farm",
				"Plan",
				"game-01-0",
				"game-11-0",
				"game-12-0",
				"game-31-0",
				"study-24-0",
				"shop",
				"Results",
				"powers",
				"map",
				"game-26-0",
				"game-sketch",
				"game-guess",
				"awards"
			]
		)
	):
		await RenderingServer.frame_post_draw
		var image := get_viewport().get_texture().get_image()
		image.resize(864, 540, Image.INTERPOLATE_LANCZOS)
		image.save_png(captures.path_join(key + ".png"))


func bounds(node: Node, key: String) -> void:
	if node is ScrollContainer:
		return
	if node is Control and node.is_visible_in_tree():
		var r: Rect2 = node.get_global_rect()
		if r.end.x > 1442 or r.end.y > 902:
			failures += 1
			if failures < 40:
				print("OVERFLOW ", key, " ", node.name, " ", r, " ", node.get("text"))
	for child in node.get_children():
		bounds(child, key)
