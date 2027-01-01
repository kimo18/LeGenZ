extends Control
var list: VBoxContainer
var signature := ""
var message: Label


func _ready() -> void:
	var v := UI.modal(self, "Powers & equipment", 1100, 804)
	message = UI.label(v, "", 19, UI.MINT, true)
	list = UI.scroll(v)
	sync()


func sync() -> void:
	var s := Session.state
	message.text = s.Note
	var key := str(
		[s.Phase, Session.target, s.Level, s.Items, s.Supply, int(s.Left / 1000), s.Cool.keys()]
	)
	if key == signature:
		return
	signature = key
	UI.clear(list)
	(
		UI
		. copy(
			list,
			"Choose a role to target a friend, their lane or their rival. Omniscience uses the category under each role.",
			18
		)
	)
	var row := UI.row(list)
	for i in 5:
		var title: String = Session.catalog.Roles[i]
		if int(s.Slot) % 5 == 2:
			title += "\n" + ["Anime", "Football", "Science", "Movies", "Anime"][i]
		UI.button(row, title, set_target.bind(i), 0, i == Session.target, 62, 16)
	var g := UI.grid(list, 2)
	for i in 5:
		var a: Dictionary = s.Powers[i]
		var wait := ceili(a.Wait / 1000.0)
		var suffix: String = (
			"  •  Lv %d" % a.Level if a.Level > s.Level else "  •  %d s" % wait if wait > 0 else ""
		)
		var btn := UI.button(
			g,
			["Q", "W", "R", "D", "F"][i] + "    " + a.Name + suffix,
			cast.bind("power", i),
			0,
			false,
			58,
			19
		)
		btn.disabled = wait > 0 or a.Level > s.Level
	UI.label(list, "EQUIPMENT", 18, UI.GOLD)
	var gear: Array = s.Items.duplicate()
	if s.Supply >= 0:
		gear.append(s.Supply)
	for id in gear:
		var it: Dictionary = Session.catalog.Items[int(id)]
		var h := UI.row(list)
		UI.texture(h, AtlasImages.relic(int(id)), 54, 54)
		UI.label(h, it.Name + "   •   " + it.Effect, 17, UI.CREAM, true)
		var wait := ceili(float(s.Cool.get(it.Name, 0)) / 1000)
		if it.CD > 0 or id >= 34:
			UI.button(h, "%d s" % wait if wait > 0 else "Use", cast.bind("item", int(id)), 118, true).disabled = (
				wait > 0
			)
		else:
			UI.label(h, "Passive", 17, UI.MUTED)


func set_target(i: int) -> void:
	Session.target = i
	sync()


func cast(action: String, i: int) -> void:
	Live.send(action, i, Session.target)
	Nav.dismiss()
