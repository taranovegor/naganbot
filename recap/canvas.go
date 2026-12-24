package recap

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"unicode"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

//go:embed fonts/Montserrat-Black.ttf
var blackTTF []byte

//go:embed fonts/Montserrat-SemiBold.ttf
var semiBoldTTF []byte

const (
	// minTextScale is how far text shrinks to fit its width before it is cut.
	minTextScale = 0.7
	// minTextSize is where shrinking stops earlier: smaller text is hard to read
	// when a phone shows the picture at a third of its width.
	minTextSize = 32
)

type fonts struct {
	black    *opentype.Font
	semiBold *opentype.Font
}

func loadFonts() (fonts, error) {
	black, err := opentype.Parse(blackTTF)
	if err != nil {
		return fonts{}, fmt.Errorf("parse black font: %w", err)
	}
	semiBold, err := opentype.Parse(semiBoldTTF)
	if err != nil {
		return fonts{}, fmt.Errorf("parse semibold font: %w", err)
	}

	return fonts{black: black, semiBold: semiBold}, nil
}

// printable drops the characters that the fonts cannot draw, such as emoji, and
// those that are invisible or go on top of other letters.
func (f fonts) printable(text string) string {
	kept := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if !unicode.IsGraphic(r) || unicode.Is(unicode.Mn, r) {
			return -1
		}
		for _, face := range []*opentype.Font{f.black, f.semiBold} {
			if index, err := face.GlyphIndex(nil, r); err != nil || index == 0 {
				return -1
			}
		}
		return r
	}, text)

	return strings.Join(strings.Fields(kept), " ")
}

type point struct{ x, y float64 }

// around returns the point at the given distance and angle (radians) from p.
func (p point) around(distance float64, angle float64) point {
	return point{p.x + distance*math.Cos(angle), p.y + distance*math.Sin(angle)}
}

// canvas draws shapes and text. All sizes and coordinates are in pixels.
type canvas struct {
	img *image.RGBA
}

func newCanvas() *canvas {
	return &canvas{img: image.NewRGBA(image.Rect(0, 0, cardWidth, cardHeight))}
}

func (c *canvas) rasterizer() *vector.Rasterizer {
	return vector.NewRasterizer(c.img.Rect.Dx(), c.img.Rect.Dy())
}

func (c *canvas) polygon(fill color.Color, points ...point) {
	r := c.rasterizer()
	r.MoveTo(float32(points[0].x), float32(points[0].y))
	for _, p := range points[1:] {
		r.LineTo(float32(p.x), float32(p.y))
	}
	r.ClosePath()
	r.Draw(c.img, c.img.Bounds(), image.NewUniform(fill), image.Point{})
}

func (c *canvas) rect(fill color.Color, x float64, y float64, width float64, height float64) {
	c.polygon(fill, point{x, y}, point{x + width, y}, point{x + width, y + height}, point{x, y + height})
}

func (c *canvas) circlePath(center point, radius float64) *vector.Rasterizer {
	// The distance of Bezier control points that makes four curves look like a circle.
	const kappa = 0.5522847498
	x, y, r, k := float32(center.x), float32(center.y), float32(radius), float32(radius*kappa)

	path := c.rasterizer()
	path.MoveTo(x+r, y)
	path.CubeTo(x+r, y+k, x+k, y+r, x, y+r)
	path.CubeTo(x-k, y+r, x-r, y+k, x-r, y)
	path.CubeTo(x-r, y-k, x-k, y-r, x, y-r)
	path.CubeTo(x+k, y-r, x+r, y-k, x+r, y)
	path.ClosePath()

	return path
}

func (c *canvas) circle(fill color.Color, center point, radius float64) {
	c.circlePath(center, radius).Draw(c.img, c.img.Bounds(), image.NewUniform(fill), image.Point{})
}

// photo draws the picture inside a circle, cropped to its central square.
func (c *canvas) photo(picture image.Image, center point, radius float64) {
	bounds := picture.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	crop := image.Rect(0, 0, side, side).Add(bounds.Min).
		Add(image.Pt((bounds.Dx()-side)/2, (bounds.Dy()-side)/2))

	left, top := int(center.x-radius), int(center.y-radius)
	size := int(math.Ceil(max(center.x-float64(left), center.y-float64(top)) + radius))
	layer := image.NewRGBA(image.Rect(left, top, left+size, top+size))
	xdraw.CatmullRom.Scale(layer, layer.Bounds(), picture, crop, xdraw.Src, nil)

	c.circlePath(center, radius).Draw(c.img, c.img.Bounds(), layer, image.Point{})
}

// turned draws what the function draws, turned clockwise around the center by the angle (radians).
func (c *canvas) turned(center point, angle float64, draw func(layer *canvas)) {
	if angle == 0 {
		draw(c)
		return
	}

	layer := newCanvas()
	draw(layer)
	sin, cos := math.Sincos(angle)
	matrix := f64.Aff3{cos, -sin, center.x - cos*center.x + sin*center.y, sin, cos, center.y - sin*center.x - cos*center.y}
	xdraw.CatmullRom.Transform(c.img, matrix, layer.img, layer.img.Bounds(), xdraw.Over, nil)
}

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

// text draws one line with its baseline at anchor.y. The visible edge of the
// letters, not their side bearing, is aligned to anchor.x, so that sizes line up.
// Text wider than maxWidth is made smaller and then cut.
func (c *canvas) text(typeface *opentype.Font, size float64, fill color.Color, anchor point, side align, maxWidth float64, text string) error {
	face, err := newFace(typeface, size)
	if err != nil {
		return err
	}
	if width := textWidth(face, text); width > maxWidth {
		face, err = newFace(typeface, max(size*maxWidth/width, smallestSize(size)))
		if err != nil {
			return err
		}
		text = cutText(face, text, maxWidth)
	}

	left, right := inkEdges(face, text)
	x := anchor.x
	switch side {
	case alignLeft:
		x -= left
	case alignCenter:
		x -= (left + right) / 2
	case alignRight:
		x -= right
	}

	drawer := font.Drawer{
		Dst:  c.img,
		Src:  image.NewUniform(fill),
		Face: face,
		Dot:  fixed.Point26_6{X: fixed.Int26_6(x * 64), Y: fixed.Int26_6(anchor.y * 64)},
	}
	drawer.DrawString(text)

	return nil
}

// lineWidth returns the width of the text at its full size.
func lineWidth(typeface *opentype.Font, size float64, text string) (float64, error) {
	face, err := newFace(typeface, size)
	if err != nil {
		return 0, err
	}

	return textWidth(face, text), nil
}

func newFace(typeface *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(typeface, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
}

// smallestSize returns the size down to which text of the given size can shrink.
func smallestSize(size float64) float64 {
	return max(size*minTextScale, min(size, minTextSize))
}

func textWidth(face font.Face, text string) float64 {
	left, right := inkEdges(face, text)

	return right - left
}

// inkEdges returns where the visible part of the text starts and ends, relative to its origin.
func inkEdges(face font.Face, text string) (left float64, right float64) {
	bounds, _ := font.BoundString(face, text)

	return float64(bounds.Min.X) / 64, float64(bounds.Max.X) / 64
}

func cutText(face font.Face, text string, maxWidth float64) string {
	// Shrinking rounds glyph widths, so a text that fits can come out a pixel too wide.
	const tolerance = 2

	if textWidth(face, text) <= maxWidth+tolerance {
		return text
	}

	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		if cut := withEllipsis(runes); textWidth(face, cut) <= maxWidth {
			return cut
		}
	}

	return ""
}

// withEllipsis marks the text as cut and drops separators that would hang before the mark.
func withEllipsis(kept []rune) string {
	return strings.TrimRight(string(kept), " _-.,") + "…"
}
