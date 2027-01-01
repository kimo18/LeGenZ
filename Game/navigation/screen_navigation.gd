extends Node
signal route(screen: String)
signal show_panel(screen: String)
signal close_panel
var current := ""
var panel := ""


func go(screen: String) -> void:
	dismiss()
	current = screen
	route.emit(screen)


func show(screen: String) -> void:
	panel = screen
	show_panel.emit(screen)


func dismiss() -> void:
	panel = ""
	close_panel.emit()


func return_home() -> void:
	Live.leave()
	Session.state = {}
	Session.ticket = {}
	Settings.pending_code = ""
	Settings.save()
	go("hall")
	await preload("res://profile/profile_sync.gd").request({"Action": "refresh"})
