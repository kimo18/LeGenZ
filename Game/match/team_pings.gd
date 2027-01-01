extends Control


func _ready() -> void:
	var v := UI.modal(self, "Team calls", 680, 480)
	UI.copy(v, "Your team can send three calls every ten seconds.")
	var grid := UI.grid(v, 2)
	for i in 7:
		UI.button(
			grid,
			[
				"Help top",
				"Help middle",
				"Help bottom",
				"Defend",
				"Coming",
				"Back away",
				"Watch here"
			][i],
			ping.bind(i),
			0,
			false,
			62
		)


func ping(i: int) -> void:
	Live.send("ping", i)
	Nav.dismiss()
