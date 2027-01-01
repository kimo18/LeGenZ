class_name AtlasImages
extends RefCounted


static func cell(sheet: String, columns: int, rows: int, index: int) -> AtlasTexture:
	var img := AtlasTexture.new()
	img.atlas = load("res://art/" + sheet + ".png")
	var size := img.atlas.get_size() / Vector2(columns, rows)
	img.region = Rect2(
		Vector2(index % columns, index / columns) * size + Vector2(2, 2), size - Vector2(4, 4)
	)
	img.filter_clip = true
	return img


static func portrait(role: int, hero: int) -> AtlasTexture:
	return cell("roles", 5, 3, hero * 5 + role)


static func relic(id: int) -> AtlasTexture:
	var order := [
		0,
		1,
		2,
		3,
		4,
		5,
		6,
		7,
		8,
		9,
		10,
		11,
		12,
		13,
		14,
		15,
		16,
		17,
		18,
		19,
		20,
		22,
		21,
		23,
		24,
		25,
		26,
		27,
		28,
		29,
		30,
		31,
		32,
		33,
		34,
		35,
		36,
		37,
		38,
		39
	]
	return cell("relics", 8, 5, order[id])
