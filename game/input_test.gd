extends SceneTree

func _initialize():
	run.call_deferred()

func tap(code):
	var event = InputEventKey.new()
	event.keycode = code
	event.pressed = true
	root.push_input(event)
	event.pressed = false
	root.push_input(event)

func run():
	var view = load("res://duel.tscn").instantiate()
	root.add_child(view)
	await process_frame
	assert(view.get_child_count() == 1)
	tap(KEY_ENTER)
	await process_frame
	assert(view.option_buttons.size() == 4)
	tap(KEY_2)
	assert(view.duel.selected == view.duel.choices[1])
	tap(KEY_3)
	assert(view.duel.selected == view.duel.choices[2])
	tap(KEY_ENTER)
	await process_frame
	assert(view.duel.answered)
	await create_timer(1.6).timeout
	assert(view.duel.index == 1 and not view.duel.answered)
	view.option_buttons[0].pressed.emit()
	view.action.pressed.emit()
	assert(view.duel.answered)
	await create_timer(1.6).timeout
	view.duel.deadline = 0
	await create_timer(1.65).timeout
	assert(view.phase == view.Phase.RESULT)
	tap(KEY_ENTER)
	assert(view.phase == view.Phase.PLAY and view.duel.index == 0)
	print("Title, keyboard, buttons, timeout and replay passed.")
	quit()
