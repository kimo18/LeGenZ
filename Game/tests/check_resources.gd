extends SceneTree

var errors := 0


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	scan("res://")
	print("Resource errors: ", errors)
	quit(1 if errors else 0)


func scan(path: String) -> void:
	for file in DirAccess.get_files_at(path):
		if file.ends_with(".gd") or file.ends_with(".tscn"):
			var value = load(path.path_join(file))
			if value == null or (value is Script and not value.can_instantiate()):
				errors += 1
				push_error(file)
	for folder in DirAccess.get_directories_at(path):
		if not folder.begins_with("."):
			scan(path.path_join(folder))
