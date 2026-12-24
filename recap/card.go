package recap

import (
	"errors"
	"image"
	"image/color"
	"math"
	"strings"

	"golang.org/x/image/font/opentype"
)

const (
	cardWidth  = 1080
	cardHeight = 1350

	// The heights of letters like "H" and "x" as parts of the font size.
	capitalHeight   = 0.7
	lowercaseHeight = 0.53

	// Vertical gaps are measured between visible edges: from the baseline of a
	// text to the top of the capital letters, or of the shape, below it.
	unit      = 8
	labelGap  = 3 * unit   // from a shape or a number to its label
	lineGap   = 4 * unit   // between the lines of one group
	titleGap  = 5.4 * unit // between the kicker and the title
	figureGap = 6 * unit   // between a chart or the big year and the text about it
	groupGap  = 8 * unit   // between groups
	margin    = 10 * unit  // on all four sides
	rowHeight = 8 * unit

	innerWidth   = cardWidth - 2*margin
	lastBaseline = cardHeight - margin

	// Twelve columns share the width.
	columnGap  = 2 * unit
	columnStep = (innerWidth + columnGap) / 12

	kickerSize = 40
	// titleSize fits the longest title, so that titles have one size on all cards.
	titleSize   = 80
	nameSize    = 84
	captionSize = 40
	rowTextSize = 38
	// The number is the loudest part of a row, and its unit is the quietest.
	rowValueSize = 46
	rowUnitSize  = 34
	// factTextSize is for rows without a rank: a label and a value with names.
	factTextSize = minTextSize

	kickerLine = margin + kickerSize*capitalHeight
	titleLine  = kickerLine + titleGap + titleSize*capitalHeight

	// rowGap is the smallest space between the left and the right text of a row.
	rowGap = 30
)

type card interface {
	draw(f fonts, avatars map[int64]image.Image) (*canvas, error)
}

type stat struct {
	value string
	label string
	// note is a second line under the label, or empty.
	note string
}

type row struct {
	// rank is the place in a ranking, or empty for a fact.
	rank  string
	left  string
	right string
	// unit says what the number on the right counts, or is empty.
	unit string
}

// writer draws several texts and keeps the first error.
type writer struct {
	*canvas
	fonts fonts
	err   error
}

// newWriter starts a card with the drawing as its background.
func newWriter(f fonts, drawing string) *writer {
	w := &writer{canvas: newCanvas(), fonts: f}
	w.draw(drawing)

	return w
}

func (w *writer) draw(drawing string) {
	if w.err == nil {
		w.err = w.drawing(drawing)
	}
}

func (w *writer) bold(size float64, fill color.Color, at point, side align, maxWidth float64, text string) {
	if w.err == nil {
		w.err = w.text(w.fonts.black, size, fill, at, side, maxWidth, text)
	}
}

func (w *writer) plain(size float64, fill color.Color, at point, side align, maxWidth float64, text string) {
	if w.err == nil {
		w.err = w.text(w.fonts.semiBold, size, fill, at, side, maxWidth, text)
	}
}

// boldCutout draws bold text with a gap around it, so that it stays clear of the shapes below.
func (w *writer) boldCutout(size float64, fill color.Color, gap color.Color, at point, maxWidth float64, text string) {
	const (
		gapWidth = 16
		copies   = 32
	)

	for i := range copies {
		shifted := at.around(gapWidth, 2*math.Pi*float64(i)/copies)
		w.bold(size, gap, shifted, alignLeft, maxWidth, text)
	}
	w.bold(size, fill, at, alignLeft, maxWidth, text)
}

// baselineBelow returns where to put a text so that the gap above its capital letters is as given.
func baselineBelow(edge float64, gap float64, size float64) float64 {
	return edge + gap + size*capitalHeight
}

func (w *writer) rows(rows []row, fill color.Color, firstLine float64) {
	const (
		rankColumn = 9 * unit
		unitGap    = 2 * unit
	)

	// All names of a list have the size that the longest one needs.
	leftSize := float64(rowTextSize)
	places := make([]rowPlace, len(rows))
	for i, r := range rows {
		place := rowPlace{start: margin, rightEdge: cardWidth - margin, rightSize: factTextSize}
		if r.rank == "" {
			leftSize = min(leftSize, factTextSize)
		} else {
			place.start += rankColumn
			place.rightSize = rowValueSize
		}
		if r.unit != "" {
			place.rightEdge -= w.width(w.fonts.semiBold, rowUnitSize, r.unit) + unitGap
		}

		// Each side can use the space that the other one leaves free.
		left := w.width(w.fonts.semiBold, leftSize, r.left)
		right := w.width(w.fonts.black, place.rightSize, r.right)
		free := place.rightEdge - place.start - rowGap
		place.leftMax, place.rightMax = max(free/2, free-right), max(free/2, free-left)
		if left > place.leftMax {
			leftSize = max(leftSize*place.leftMax/left, minTextSize)
		}
		places[i] = place
	}

	for i, r := range rows {
		place := places[i]
		y := firstLine + float64(i)*rowHeight
		if r.rank != "" {
			w.rank(fill, y, r.rank)
		}
		w.plain(leftSize, fill, point{place.start, y}, alignLeft, place.leftMax, r.left)
		w.bold(place.rightSize, fill, point{place.rightEdge, y}, alignRight, place.rightMax, r.right)
		if r.unit != "" {
			w.plain(rowUnitSize, fill, point{cardWidth - margin, y}, alignRight, innerWidth, r.unit)
		}
	}
}

// rowPlace is the space for the texts of one row.
type rowPlace struct {
	start     float64
	rightEdge float64
	leftMax   float64
	rightMax  float64
	rightSize float64
}

func (w *writer) width(typeface *opentype.Font, size float64, text string) float64 {
	width, err := lineWidth(typeface, size, text)
	w.err = errors.Join(w.err, err)

	return width
}

// rank draws the place as a medal, so that it does not look like a part of the
// name or a score. The digit has the color of the background.
func (w *writer) rank(fill color.Color, baseline float64, place string) {
	const (
		radius    = 24
		digitSize = 34
	)

	center := point{margin + radius, baseline - rowTextSize*capitalHeight/2}
	background := w.img.At(int(center.x), int(center.y))
	w.circle(fill, center, radius)
	w.bold(digitSize, background, point{center.x, center.y + digitSize*capitalHeight/2}, alignCenter, 2*radius, place)
}

type coverCard struct {
	kicker string
	bot    string
	title  string
	chat   string
	stats  []stat
}

func (card coverCard) draw(f fonts, _ map[int64]image.Image) (*canvas, error) {
	const (
		yearBottom = 958
		chatSize   = 48
		valueSize  = 96
		labelSize  = 36
		noteSize   = minTextSize

		labelLine = lastBaseline - noteSize*capitalHeight - labelGap
		valueLine = labelLine - labelSize*capitalHeight - labelGap
	)
	w := newWriter(f, "cover")

	w.plain(kickerSize, cream, point{margin, kickerLine}, alignLeft, innerWidth/2, card.kicker)
	w.plain(kickerSize, cream, point{margin, baselineBelow(kickerLine, lineGap, kickerSize)}, alignLeft, innerWidth/2, card.bot)
	w.boldCutout(400, cream, ink, point{margin, yearBottom}, innerWidth, card.title)
	w.plain(chatSize, cream, point{margin, baselineBelow(yearBottom, figureGap, chatSize)}, alignLeft, innerWidth, card.chat)

	// Columns of equal width are too narrow for the longest texts.
	free := float64(innerWidth)
	widths := make([]float64, len(card.stats))
	for i, s := range card.stats {
		widths[i] = max(
			w.width(w.fonts.black, valueSize, s.value),
			w.width(w.fonts.semiBold, labelSize, s.label),
			w.width(w.fonts.semiBold, noteSize, s.note),
		)
		free -= widths[i]
	}

	// Three columns have two gaps and fill the width. Two columns leave a space of one gap on the right.
	gap := free / 2
	x := float64(margin)
	for i, s := range card.stats {
		w.bold(valueSize, gold, point{x, valueLine}, alignLeft, widths[i], s.value)
		w.plain(labelSize, cream, point{x, labelLine}, alignLeft, widths[i], s.label)
		w.plain(noteSize, cream, point{x, lastBaseline}, alignLeft, widths[i], s.note)
		x += widths[i] + gap
	}

	return w.canvas, w.err
}

// playerCard shows the winner of a nomination and the players or facts next to it.
type playerCard struct {
	motif    motif
	kicker   string
	bot      string
	title    string
	playerID int64
	name     string
	caption  string
	rows     []row
}

func (card playerCard) draw(f fonts, avatars map[int64]image.Image) (*canvas, error) {
	const (
		// There is always space for two rows, so that nothing jumps from one picture
		// of the album to the next.
		firstRow    = lastBaseline - rowHeight
		captionLine = firstRow - rowTextSize*capitalHeight - groupGap
		nameLine    = captionLine - captionSize*capitalHeight - lineGap
	)
	w := newWriter(f, card.motif.drawing)

	w.header(card.kicker, card.bot, card.title, card.motif.text)
	card.drawAvatar(w, avatars[card.playerID])
	if card.motif.front != "" {
		w.draw(card.motif.front)
	}

	w.bold(nameSize, card.motif.text, point{margin, nameLine}, alignLeft, innerWidth, card.name)
	w.plain(captionSize, card.motif.text, point{margin, captionLine}, alignLeft, innerWidth, card.caption)
	w.rows(card.rows, card.motif.text, firstRow)

	return w.canvas, w.err
}

// drawAvatar draws the first letter of the name if there is no picture.
func (card playerCard) drawAvatar(w *writer, avatar image.Image) {
	// cover hides the edge of the disc that the drawing has in this place.
	const cover = 1

	place := card.motif.avatar
	if avatar != nil {
		w.turned(place.center, place.turn, func(layer *canvas) { layer.photo(avatar, place.center, place.radius+cover) })
		return
	}

	size := place.radius * 1.1
	initial := strings.ToUpper(string([]rune(card.name)[:1]))
	w.turned(place.center, place.initialTurn, func(layer *canvas) {
		letter := &writer{canvas: layer, fonts: w.fonts}
		letter.bold(size, card.motif.text, point{place.center.x, place.center.y + size*capitalHeight/2}, alignCenter, 2*place.radius, initial)
		w.err = errors.Join(w.err, letter.err)
	})
}

// consolationCard is shown instead of the statistics when there is too little data.
type consolationCard struct {
	title []string
	lines []string
}

func (card consolationCard) draw(f fonts, _ map[int64]image.Image) (*canvas, error) {
	const (
		textSize  = 120
		lineSize  = 42
		linesStep = lineSize*capitalHeight + lineGap
		titleStep = textSize*capitalHeight + lineGap
	)
	firstLine := lastBaseline - float64(len(card.lines)-1)*linesStep
	firstTitle := firstLine - lineSize*capitalHeight - groupGap - float64(len(card.title)-1)*titleStep
	w := newWriter(f, "revolver")

	for i, line := range card.title {
		w.bold(textSize, ink, point{margin, firstTitle + float64(i)*titleStep}, alignLeft, innerWidth, line)
	}
	for i, line := range card.lines {
		w.plain(lineSize, ink, point{margin, firstLine + float64(i)*linesStep}, alignLeft, innerWidth, line)
	}

	return w.canvas, w.err
}

func (w *writer) header(kicker string, bot string, title string, fill color.Color) {
	w.plain(kickerSize, fill, point{margin, kickerLine}, alignLeft, innerWidth/2, kicker)
	w.plain(kickerSize, fill, point{cardWidth - margin, kickerLine}, alignRight, innerWidth/2, bot)
	w.bold(titleSize, fill, point{margin, titleLine}, alignLeft, innerWidth, title)
}
