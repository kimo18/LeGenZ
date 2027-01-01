extends VBoxContainer
const SceneList = preload("res://minigames/scene_index.gd")
var current_key := ""
var view: Control
var status: Label
var submitted_at := 0


func sync() -> void:
	var s := Session.state
	var key := str(
		[
			s.Phase,
			s.Question,
			s.Locked,
			s.CanAct,
			s.StudyLeft > 0,
			s.Card,
			s.Paused,
			s.Target,
			s.Finished
		]
	)
	if current_key == key:
		if (
			is_instance_valid(view)
			and view.has_method("enable_retry")
			and Time.get_ticks_msec() - submitted_at > 850
		):
			view.enable_retry()
		return
	current_key = key
	UI.clear(self)
	view = null
	if s.Paused:
		waiting("Practice paused", "Use Pause / Play to resume.")
	elif s.Phase == "Plan":
		waiting(
			"Plan the next push",
			s.Preview if s.Preview != "" else "Choose a route, ping your team or visit the shop."
		)
	elif s.Card == null:
		waiting("Waiting for the shared break", "Your board is complete. Tower hits land together.")
	elif s.Locked:
		waiting(
			"Locked in",
			(
				s.Feedback
				if s.Feedback != "" and Settings.options.Captions
				else "Your move has been sealed."
			)
		)
	elif s.Card.Kind == "study":
		view = preload("res://minigames/visuals/study_clue.gd").new()
		add_child(view)
		view.build(s.Card.Study, s.Age)
	elif not s.CanAct:
		waiting(s.Card.Prompt, s.Advice)
		if int(s.Game) == 30:
			var tiles := UI.grid(self, 4)
			for tile in s.Card.Options:
				UI.label(tiles, tile, 19, UI.GOLD, true)
	else:
		# The auction switches from bid buttons to a text round for its winner.
		if s.Game == 10 and s.Card.Kind == "text":
			view = preload("res://minigames/controls/text_input.gd").new()
		elif s.Card.Kind == "drawing":
			view = preload("res://minigames/controls/sketch_input.gd").new()
		else:
			var path: String = SceneList.PATHS[int(s.Game)]
			var scene := load(path) as PackedScene
			view = scene.instantiate()
		add_child(view)
		view.size_flags_vertical = SIZE_EXPAND_FILL
		view.submitted.connect(send_move)
		view.build(s.Card)


func waiting(title: String, description: String) -> void:
	var s := Session.state
	var art: Texture2D = load("res://art/bridges.png")
	if s.Event != "":
		art = AtlasImages.cell(
			"dragon", 2, 2, {"Dragon": 0, "Oracle": 1, "Titan": 2}.get(s.Event, 3)
		)
	UI.texture(self, art, 912, 254 if s.Game == 30 else 306)
	UI.copy(self, title, 29, UI.GOLD).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	UI.copy(self, description, 20, UI.CREAM).horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER


func send_move(picks: Array, text: String) -> void:
	var s := Session.state
	submitted_at = Time.get_ticks_msec()
	if s.Card.Kind == "drawing":
		Live.send("sketch", 0, 0, {"Picks": picks})
	elif s.get("Partner", false):
		Live.send("partner", 0, 0, {"Picks": picks})
	elif int(s.Target) != int(s.Slot) and not picks.is_empty():
		Live.send("suggest", picks[0], int(s.Target) % 5)
		Session.problem.emit("Suggestion sent to your teammate.")
	else:
		Live.send("answer", 0, 0, {"Picks": picks, "Text": text})
