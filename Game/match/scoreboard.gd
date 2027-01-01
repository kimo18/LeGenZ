extends Control


func _ready() -> void:
	var v := UI.modal(self, "Ten players", 1090, 810)
	preload("res://results/score_rows.gd").render(v, Session.state)
