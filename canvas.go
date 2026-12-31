package yolo

import (
	"math"
	"strings"
)

// Yolo is choreographed on a stage of this size, and scaled onto the canvas.
const (
	stageW = 48
	stageH = 16
)

// canvas is a grid of square dots.
type canvas struct {
	w, h  int
	scale float64 // canvas dots per unit of the stage
	dots  [stageH][stageW]ink
}

func newCanvas(s Style) *canvas {
	if s == Medium {
		return &canvas{w: 36, h: 12, scale: 0.75}
	}
	return &canvas{w: stageW, h: stageH, scale: 1}
}

// project converts a point on the stage to the position of a dot.
func (c *canvas) project(p vec) (x, y int) {
	// Dots are addressed by their centers.
	at := func(v float64) int { return int(math.Round((v+0.5)*c.scale - 0.5)) }
	return at(p.x), at(p.y)
}

func (c *canvas) set(x, y int, k ink) {
	if x >= 0 && x < c.w && y >= 0 && y < c.h {
		c.dots[y][x] = k
	}
}

// render draws two square dots per cell, one above the other, using the
// foreground color for one and the background for the other.
func (c *canvas) render(b *strings.Builder, mode ColorMode) {
	for row := range c.h / 2 {
		if row > 0 {
			b.WriteByte('\n')
		}
		fg, bg := none, none
		for col := range c.w {
			top, bottom := c.dots[row*2][col], c.dots[row*2+1][col]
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
