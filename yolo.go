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
	"unicode/utf8"
)

// Width and Height are the size of the drawing in terminal cells. A label takes
// one more line below it.
const (
	Width  = 36
	Height = 6
)

// Frame is one moment of the animation. Rendering is a pure function of its
// fields.
type Frame struct {
	Label   string        // status text below the drawing, if any
	Elapsed time.Duration // time since the animation started
}

// Render returns the drawing, above the label if there is one, as lines
// separated by newlines, without a trailing one. Line breaks in the label
// become spaces. It is centered below Yolo, and trimmed if it is wider.
func (f Frame) Render(mode ColorMode) string {
	var b strings.Builder
	c := new(canvas)
	draw(c, max(f.Elapsed, 0).Seconds())
	c.render(&b, mode)
	if f.Label != "" {
		b.WriteByte('\n')
		b.WriteString(center(trim(oneLine(f.Label))))
	}
	return b.String()
}

// trim shortens s to the width of the drawing, ending it with dots if anything
// was cut, and counting a cell for each rune.
func trim(s string) string {
	const dots = "..."
	r := []rune(s)
	if len(r) <= Width {
		return s
	}
	return strings.TrimRight(string(r[:Width-len(dots)]), " ") + dots
}

// center indents s to the middle of the drawing, counting a cell for each rune.
func center(s string) string {
	// Yolo's head is centered just right of the middle, so round up.
	indent := (Width - utf8.RuneCountInString(s) + 1) / 2
	return strings.Repeat(" ", max(indent, 0)) + s
}

func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
}
