class_name DraftPool
extends RefCounted


static func role(id: int) -> int:
	if id in [46, 49, 50, 52]:
		return 5
	if id == 51:
		return 1
	return [2, 1, 0, 3, 4][(id - 1) / 10]
