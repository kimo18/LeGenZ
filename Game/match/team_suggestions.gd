extends Control
var body: VBoxContainer
var last_id := ""


func _ready() -> void:
	var panel := UI.modal(self, "Collective Intelligence", 940, 720)
	UI.copy(
		panel, "Only the selected teammate can lock their answer. Your own timer is still running."
	)
	body = UI.scroll(panel)
	sync()


func sync() -> void:
	var offer: Variant = Session.state.get("Suggest")
	if offer == null:
		Nav.dismiss()
		return
	if offer.ID == last_id:
		return
	last_id = offer.ID
	UI.clear(body)
	UI.copy(body, offer.Name + "   •   " + offer.Card.Prompt, 25, UI.GOLD)
	if offer.Card.Art != "":
		preload("res://minigames/visuals/visual_prompt.gd").render(body, offer.Card.Art)
	var g := UI.grid(body, 2)
	for j in offer.Card.Options.size():
		if offer.Card.Options[j] != "":
			UI.button(g, offer.Card.Options[j], suggest.bind(j, int(offer.Role), offer.ID))


func suggest(index: int, role: int, id: String) -> void:
	Live.send("suggest", index, role, {"Question": id})
	Nav.dismiss()
