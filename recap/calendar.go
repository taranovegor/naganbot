package recap

import (
	"image"
	"image/color"
	"math"
	"slices"
)

type bar struct {
	label string
	value int
}

// chart is a series of values with a headline about the highest one.
type chart struct {
	headline stat
	bars     []bar
	peak     int
}

// share returns the size of a value next to the highest one, from 0 to 1.
func (c chart) share(index int) float64 {
	return float64(c.bars[index].value) / float64(max(c.bars[c.peak].value, 1))
}

// isPeak is false for all values when there is nothing to count.
func (c chart) isPeak(index int) bool {
	return index == c.peak && c.bars[index].value > 0
}

// calendarCard shows weekdays as drips and months as stacks of paper.
type calendarCard struct {
	kicker   string
	bot      string
	title    string
	weekdays chart
	months   chart
}

func (card calendarCard) draw(f fonts, _ map[int64]image.Image) (*canvas, error) {
	// headlineGap puts the charts at the heights that the drawing expects.
	const headlineGap = 11.225 * unit

	w := newWriter(f, "calendar")

	w.header(card.kicker, card.bot, card.title, ink)
	bottom := w.headline(card.weekdays.headline, ink, titleLine+headlineGap)
	bottom = w.week(card.weekdays, bottom+figureGap)

	// The drawing has the edge of the sheet and the stain above the drips at the same heights.
	sheetTop := bottom + margin
	bottom = w.headline(card.months.headline, ink, sheetTop+headlineGap)
	w.columns(card.months, bottom+figureGap)

	return w.canvas, w.err
}

// headline draws its text below top and returns the lowest baseline.
func (w *writer) headline(s stat, fill color.Color, top float64) float64 {
	const valueSize = 72

	valueLine := baselineBelow(top, 0, valueSize)
	labelLine := baselineBelow(valueLine, lineGap, captionSize)
	w.bold(valueSize, fill, point{margin, valueLine}, alignLeft, innerWidth, s.value)
	w.plain(captionSize, fill, point{margin, labelLine}, alignLeft, innerWidth, s.label)

	return labelLine
}

// week draws the days as drips from the stain in the drawing. The length of a drip
// shows the value, and so does its color, from the dark stain to the red of the
// highest value. It returns the baseline of the labels.
func (w *writer) week(c chart, top float64) float64 {
	const (
		labelSize   = 32
		stainHeight = 16
		longest     = 108
		shortest    = 14 // so that even a single shot is seen
		// contrast keeps the average days darker than the bloodiest one.
		contrast = 1.5

		labelOffset = stainHeight + longest + labelGap + labelSize*lowercaseHeight
	)

	step := float64(innerWidth) / float64(len(c.bars))
	for i, b := range c.bars {
		x := margin + step*(float64(i)+0.5)
		if b.value > 0 {
			fill := blend(stain, blood, math.Pow(c.share(i), contrast))
			w.drip(fill, point{x, top + stainHeight}, max(longest*c.share(i), shortest), c.share(i), i)
		}
		w.plain(labelSize, ink, point{x, top + labelOffset}, alignCenter, step, b.label)
	}

	return top + labelOffset
}

// drip hangs from the given point of a straight edge. A short one is a flat
// bulge, a long one has a thin neck and a heavy end. Grown is the length as a
// part of the longest one. The index gives neighbours slightly different shapes,
// always the same for the same day. The color changes smoothly from the stain to fill.
func (c *canvas) drip(fill color.RGBA, from point, length float64, grown float64, index int) {
	const (
		// necked is the length at which a drip gets its neck.
		necked = 44
		// pull makes a curve look like a quarter of a circle.
		pull = 0.55
		// overlap hides the seam between the drip and the edge.
		overlap = 1
		// fade is the part of the length where the color changes.
		fade = 0.7
	)
	// Drips spread along the edge until they meet, here more and there less.
	spreads := [][2]float64{{62, 60}, {70, 66}, {64, 60}, {70, 68}, {62, 64}, {66, 58}, {72, 60}}

	neck := 20 - 8*grown
	end := min(13+8*grown, 0.75*length)
	waist := (0.32 + 0.12*grown) * length
	center := length - min(1.15*end, 0.5*length)
	// side goes from the edge down to the tip, as cubic curves.
	side := func(spread float64) [][4]point {
		spread *= min(0.4+0.8*grown, 1)
		if length < necked {
			return [][4]point{{{spread, -overlap}, {spread * 0.25, 0}, {spread * 0.52, length}, {0, length}}}
		}
		return [][4]point{
			{{spread, -overlap}, {neck + (spread-neck)*0.45, 0}, {neck, waist * 0.35}, {neck, waist}},
			{{neck, waist}, {neck, waist + (center-waist)*0.5}, {end, center - (center-waist)*0.4}, {end, center}},
			{{end, center}, {end, center + (length-center)*pull}, {end * pull, length}, {0, length}},
		}
	}

	path := c.rasterizer()
	place := func(p point, direction float64) (float32, float32) {
		return float32(from.x + direction*p.x), float32(from.y + p.y)
	}
	curve := func(first point, second point, end point, direction float64) {
		x1, y1 := place(first, direction)
		x2, y2 := place(second, direction)
		x3, y3 := place(end, direction)
		path.CubeTo(x1, y1, x2, y2, x3, y3)
	}
	spread := spreads[index%len(spreads)]
	left, right := side(spread[0]), side(spread[1])
	path.MoveTo(place(right[0][0], 1))
	for _, b := range right {
		curve(b[1], b[2], b[3], 1)
	}
	for _, b := range slices.Backward(left) {
		curve(b[2], b[1], b[0], -1)
	}
	path.ClosePath()
	path.Draw(c.img, c.img.Bounds(), fall{Rectangle: c.img.Bounds(), from: stain, to: fill, top: from.y, height: fade * length}, image.Point{})
}

// fall is a picture whose color changes from the top down.
type fall struct {
	image.Rectangle
	from, to    color.RGBA
	top, height float64
}

func (f fall) ColorModel() color.Model { return color.RGBAModel }

func (f fall) Bounds() image.Rectangle { return f.Rectangle }

func (f fall) At(_ int, y int) color.Color {
	share := min(max((float64(y)-f.top)/f.height, 0), 1)

	// The change starts and ends slowly, so that neither end shows as a line.
	return blend(f.from, f.to, share*share*(3-2*share))
}

// blend returns the color at the share of the way between two colors.
func blend(from color.RGBA, to color.RGBA, share float64) color.RGBA {
	channel := func(a uint8, b uint8) uint8 {
		return uint8(float64(a)*(1-share) + float64(b)*share)
	}

	return color.RGBA{channel(from.R, to.R), channel(from.G, to.G), channel(from.B, to.B), 0xFF}
}

// columns fills the space from top to the bottom margin with stacks of paper.
// The height of a stack shows the value. An empty month has one sheet.
func (w *writer) columns(c chart, top float64) {
	const (
		sheet     = 6
		lowest    = 14 // so that even a single game is more than an empty month
		labelSize = 28
		width     = columnStep - columnGap
		bottom    = lastBaseline - labelSize*lowercaseHeight - labelGap
	)

	for i, b := range c.bars {
		x := margin + columnStep*float64(i)
		fill := ink
		if c.isPeak(i) {
			fill = red
		}
		if b.value == 0 {
			w.rect(fill, x, bottom-sheet, width, sheet)
		} else {
			w.stack(fill, point{x, bottom}, width, max((bottom-top)*c.share(i), lowest), i)
		}
		w.plain(labelSize, ink, point{x + width/2, lastBaseline}, alignCenter, columnStep, b.label)
	}
}

// stack draws a pile of paper seen a little from above. Corner is its lower left
// one. The index makes the piles differ, always in the same way for the same month.
func (c *canvas) stack(fill color.Color, corner point, width float64, height float64, index int) {
	const (
		skew = 12
		line = 2.5
		// space is the smallest distance between the upper edge and a line.
		space = 12
	)
	turns := []float64{1.2, 4.8, 3, 6, 0, 3.6, 1.8}
	layers := []float64{34, 16, 26, 44, 14, 30, 20}

	depth := min(20, height*0.6)
	left, right, bottom := corner.x, corner.x+width, corner.y
	top := bottom - height
	front := top + depth
	c.polygon(fill, point{left, front}, point{left + skew, top}, point{right, top},
		point{right, bottom - depth}, point{right - skew, bottom}, point{left, bottom})

	// The upper sheet lies askew.
	turn := turns[index%len(turns)]
	c.polygon(cream, point{left + 4, front - 2 - turn/3}, point{left + skew + 2 + turn, top + 3},
		point{right - 5, top + 3 + turn/3}, point{right - skew - 1 - turn/2, front - 2})

	layer := 3 * index
	for y := bottom - layers[layer%len(layers)]; y > front+space; y -= layers[layer%len(layers)] {
		c.polygon(cream, point{left, y}, point{right - skew, y}, point{right, y - depth},
			point{right, y - depth + line}, point{right - skew, y + line}, point{left, y + line})
		layer++
	}
}
