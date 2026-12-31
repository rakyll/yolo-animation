// Package yolo animates Yolo the octopus, the Agent Substrate mascot, in the
// terminal while agents run.
//
// For a command line program, use [Start]:
//
//	y := yolo.Start(os.Stderr, "")
//	defer y.Stop()
//	runAgents()
//	y.Done("All 8 done")
//
// To embed Yolo in a TUI that owns the screen, render each [Frame] yourself.
package yolo

import (
	"strings"
	"time"
)

// Style selects the size Yolo is drawn at.
type Style int

const (
	// Medium draws solid pixels, 36 cells wide and 6 tall.
	Medium Style = iota
	// Large draws solid pixels, 48 cells wide and 8 tall.
	Large
)

// Size returns the size of the drawing in terminal cells. A label takes one
// more line above it.
func (s Style) Size() (width, height int) {
	c := newCanvas(s)
	return c.w, c.h / 2
}

// Frame is one moment of the animation. Rendering is a pure function of its
// fields.
type Frame struct {
	Style   Style
	Label   string        // text above the drawing, if any
	Elapsed time.Duration // time since the animation started
}

// Render returns the drawing, below the label if there is one, as lines
// separated by newlines, without a trailing one. Line breaks in the label
// become spaces.
func (f Frame) Render(mode ColorMode) string {
	var b strings.Builder
	if f.Label != "" {
		b.WriteString(oneLine(f.Label))
		b.WriteByte('\n')
	}
	c := newCanvas(f.Style)
	draw(c, max(f.Elapsed, 0).Seconds())
	c.render(&b, mode)
	return b.String()
}

func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
}
