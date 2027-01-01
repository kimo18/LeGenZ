extends Control
var wallet: Label
var tabs: HBoxContainer
var grid: GridContainer
var bag: HBoxContainer
var info: VBoxContainer
var note: Label
var group := 0
var selected := 0
var signature := ""
const STARTS := [0, 8, 16, 26, 34, 40]
const GROUPS := ["Basic", "Advanced", "Legendary", "Disrupt", "Supplies"]


func _ready() -> void:
	var body := UI.modal(self, "Relic shop", 1280, 818)
	var h := UI.row(body)
	wallet = UI.label(h, "", 24, UI.GOLD, true)
	note = UI.label(h, "", 18, UI.MINT, true)
	tabs = UI.row(body)
	var split := UI.row(body, 24)
	split.size_flags_vertical = SIZE_EXPAND_FILL
	grid = UI.grid(split, 4)
	grid.custom_minimum_size.x = 800
	info = UI.col(split, 12)
	UI.expand(info)
	UI.label(body, "EQUIPMENT   /   SIX SLOTS + ONE SUPPLY", 16, UI.MUTED)
	bag = UI.row(body)
	sync()


func sync() -> void:
	var s := Session.state
	if not s.Phase in ["Loadout", "Farm", "Plan"]:
		Nav.dismiss()
		return
	wallet.text = "%d G    /    %02d s remaining" % [s.Gold, ceil(Session.remaining("Left"))]
	note.text = s.Note
	var key := str([s.Items, s.Supply, s.Gold, s.Undo, group, selected])
	if key == signature:
		return
	signature = key
	for holder in [tabs, grid, info, bag]:
		UI.clear(holder)
	for i in 5:
		UI.button(tabs, GROUPS[i], choose.bind(STARTS[i]), 0, i == group)
	for i in range(STARTS[group], STARTS[group + 1]):
		var card := UI.col(grid, 3)
		UI.expand(card)
		UI.texture(card, AtlasImages.relic(i), 80, 78).size_flags_horizontal = SIZE_SHRINK_CENTER
		UI.button(
			card,
			"%s\n%d G" % [Session.catalog.Items[i].Name, s.Costs[i]],
			choose.bind(i),
			0,
			i == selected,
			58,
			15
		)
	var item: Dictionary = Session.catalog.Items[selected]
	UI.label(info, item.Name, 29, UI.GOLD, false, true)
	UI.copy(info, item.Effect, 21, UI.CREAM)
	if item.Parts != null:
		for k in item.Parts:
			UI.button(
				info,
				"Part   •   " + Session.catalog.Items[int(k)].Name,
				choose.bind(int(k)),
				0,
				false,
				48,
				17
			)
	UI.copy(
		info,
		"List price  %d G     /     Credit  %d G" % [item.Price, item.Price - s.Costs[selected]],
		18
	)
	if item.CD > 0:
		UI.label(info, "Cooldown   %d seconds" % item.CD, 18, UI.MUTED)
	UI.space(info)
	if int(s.Supply) == selected or s.Items.has(float(selected)):
		UI.button(info, "Sell   •   %d G" % (item.Price / 2), UI.send("sell", selected))
	else:
		UI.button(info, "Buy   •   %d G" % s.Costs[selected], UI.send("buy", selected), 0, true).disabled = (
			s.Gold < s.Costs[selected]
		)
	UI.button(info, "Undo last purchase", UI.send("undo")).disabled = not s.Undo
	for j in 7:
		var id := int(s.Supply) if j == 6 else int(s.Items[j]) if j < s.Items.size() else -1
		if id >= 0:
			UI.button(bag, Session.catalog.Items[id].Name, choose.bind(id), 0, false, 50, 15)
		else:
			UI.button(bag, "Supply" if j == 6 else "+", choose.bind(34 if j == 6 else 0)).disabled = (
				j != 6
			)


func choose(id: int) -> void:
	selected = id
	for j in 5:
		if id >= STARTS[j]:
			group = j
	sync()
