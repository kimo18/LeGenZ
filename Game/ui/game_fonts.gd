extends RefCounted

# The web export cannot rely on the player's installed fonts for arrows and puzzle shapes.
const SYMBOLS := preload("res://ui/fonts/DejaVuSans.ttf")
const HEADING := preload("res://ui/fonts/DejaVuSerif-Bold.ttf")
static var body_font: FontVariation


static func body() -> Font:
	if body_font == null:
		body_font = FontVariation.new()
		body_font.base_font = ThemeDB.fallback_font
		body_font.fallbacks = [SYMBOLS]
	return body_font
