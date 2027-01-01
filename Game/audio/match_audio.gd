extends Node

var impact := AudioStreamPlayer.new()
var warning := AudioStreamPlayer.new()


func _ready() -> void:
	impact.stream = load("res://audio/tower_hit.wav")
	impact.volume_db = -7.0
	add_child(impact)
	warning.stream = load("res://audio/time_warning.wav")
	warning.volume_db = -13.0
	add_child(warning)


func tower_damage() -> void:
	# One cue for all hits resolved on the same tick.
	if Settings.options.Sound and not impact.playing:
		impact.play()


func five_seconds() -> void:
	if Settings.options.Sound and not warning.playing:
		warning.play()


func silence() -> void:
	impact.stop()
	warning.stop()


func _exit_tree() -> void:
	silence()
