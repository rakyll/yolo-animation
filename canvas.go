package yolo

import (
	"math"
	"strings"
)

// Yolo is laid out on a stage of this size, and scaled onto the canvas.
const (
	stageW = 48
	scale  = 0.75 // pixels per unit of the stage
)

// canvas is a grid of square pixels, two to a terminal cell.
type canvas [Height * 2][Width]ink

// project converts a point on the stage to the position of a pixel.
func project(p vec) (x, y int) {
	// Pixels are addressed by their centers.
	at := func(v float64) int { return int(math.Round((v+0.5)*scale - 0.5)) }
	return at(p.x), at(p.y)
}

func (c *canvas) set(x, y int, k ink) {
	if x >= 0 && x < Width && y >= 0 && y < len(c) {
		c[y][x] = k
	}
}

// render draws two pixels per cell, one above the other, using the
// foreground color for one and the background for the other.
func (c *canvas) render(b *strings.Builder, mode ColorMode) {
	for row := range Height {
		if row > 0 {
			b.WriteByte('\n')
		}
		fg, bg := none, none
		for col := range Width {
			top, bottom := c[row*2][col], c[row*2+1][col]
			if mode == NoColor {
				top, bottom = top.silhouette(), bottom.silhouette()
			}
			glyph, wantFG, wantBG := '▀', top, bottom
			switch {
			case top == none && bottom == none:
				glyph, wantFG = ' ', fg
			case top == bottom:
				glyph, wantBG = '█', none
			case top == none:
				glyph, wantFG, wantBG = '▄', bottom, none
			}
			if wantBG == none && bg != none {
				b.WriteString(mode.reset())
				fg, bg = none, none
			}
			if wantFG != fg && glyph != ' ' {
				b.WriteString(mode.paint(wantFG))
				fg = wantFG
			}
			if wantBG != bg {
				b.WriteString(mode.paintBackground(wantBG))
				bg = wantBG
			}
			b.WriteRune(glyph)
		}
		if fg != none || bg != none {
			b.WriteString(mode.reset())
		}
	}
}
