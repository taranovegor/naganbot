package recap

import (
	"embed"
	"fmt"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed drawings/*.svg
var drawings embed.FS

// drawing draws an SVG file over the whole canvas. A file with elements that the
// renderer does not support, such as clip paths, is an error.
func (c *canvas) drawing(name string) error {
	file, err := drawings.Open("drawings/" + name + ".svg")
	if err != nil {
		return fmt.Errorf("open drawing: %w", err)
	}
	defer file.Close()

	icon, err := oksvg.ReadIconStream(file, oksvg.StrictErrorMode)
	if err != nil {
		return fmt.Errorf("parse drawing %s: %w", name, err)
	}
	icon.SetTarget(0, 0, cardWidth, cardHeight)
	icon.Draw(rasterx.NewDasher(cardWidth, cardHeight, rasterx.NewScannerGV(cardWidth, cardHeight, c.img, c.img.Bounds())), 1)

	return nil
}
