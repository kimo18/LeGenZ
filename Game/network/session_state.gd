extends Node
signal changed
signal problem(reason: String)
signal profile_changed
var challenge := ""
var pending_name := ""
var token := ""
var profile := {}
var catalog := {}
var ticket := {}
var state := {}
var received := 0
var contact := ""
var cup_code := ""
var chosen_mode := "Private"
var chosen_seat := 2
var chosen_code := ""
var target := 2
var selected_game := 1
var report_id := ""
var reconnecting := false


func accept(snapshot: Dictionary) -> void:
	if state.get("Phase", "") != snapshot.Phase and snapshot.has("Slot"):
		target = int(snapshot.Slot) % 5
	state = snapshot
	received = Time.get_ticks_msec()
	changed.emit()


func remaining(key: String) -> float:
	var elapsed := 0 if state.get("Paused", false) else Time.get_ticks_msec() - received
	return maxf(0.0, (float(state.get(key, 0)) - elapsed) / 1000.0)
