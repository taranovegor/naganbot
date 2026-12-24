package recap

import "image/color"

// The texts and the parts that depend on statistics use these colors. The
// drawings have the same ones.
var (
	ink   = color.RGBA{0x1B, 0x12, 0x16, 0xFF}
	cream = color.RGBA{0xF2, 0xE7, 0xD2, 0xFF}
	red   = color.RGBA{0xA6, 0x18, 0x25, 0xFF}
	gold  = color.RGBA{0xC6, 0x9A, 0x47, 0xFF}
	stain = color.RGBA{0x32, 0x0D, 0x17, 0xFF}
	blood = color.RGBA{0x8A, 0x0F, 0x1C, 0xFF}
)

// motif is the decoration of a nomination.
type motif struct {
	drawing string
	// front is the drawing that lies on top of the avatar, or empty.
	front  string
	text   color.Color
	avatar avatarPlace
}

// avatarPlace is where the drawing has an empty disc for the avatar.
type avatarPlace struct {
	center point
	radius float64
	// The angles are in radians, clockwise.
	turn        float64
	initialTurn float64
}

var middle = avatarPlace{center: point{540, 601.2}, radius: 168.3}

var (
	crosshair = motif{drawing: "crosshair", front: "crosshair-front", text: ink, avatar: middle}
	clover    = motif{drawing: "clover", text: cream, avatar: middle}
	bullets   = motif{drawing: "bullets", text: ink, avatar: middle}
	graph     = motif{drawing: "graph", text: cream, avatar: middle}
	bell      = motif{drawing: "bell", text: ink, avatar: avatarPlace{center: point{546.34, 575.27}, radius: 126.74, turn: 0.24, initialTurn: 0.24}}
	king      = motif{drawing: "king", text: cream, avatar: avatarPlace{center: point{655.41, 610.86}, radius: 109.05, turn: 1.6372}}
	swords    = motif{drawing: "swords", text: ink, avatar: middle}
)
