package yolo

import (
	"fmt"
	"os"
	"strings"
)

// ColorMode selects the escape sequences used to color a frame.
type ColorMode int

const (
	NoColor   ColorMode = iota // solid shapes, no escape sequences
	ANSI256                    // 256-color palette
	TrueColor                  // 24-bit color
)

// DetectColorMode picks a mode from NO_COLOR, COLORTERM and TERM.
func DetectColorMode() ColorMode {
	term := os.Getenv("TERM")
	switch ct := os.Getenv("COLORTERM"); {
	case os.Getenv("NO_COLOR") != "" || term == "" || term == "dumb":
		return NoColor
	case ct == "truecolor" || ct == "24bit" || strings.Contains(term, "direct"):
		return TrueColor
	}
	return ANSI256
}

type ink uint8

const (
	none ink = iota
	body
	shade
	blue
	yellow
	pink
	eye // face inks from here on; see silhouette
	glint
	mouth
	inkCount
)

// palette holds Yolo's colors, sampled from the Agent Substrate logo.
var palette = [inkCount]struct {
	r, g, b uint8
	ansi    uint8
}{
	body:   {0x63, 0xd7, 0x6c, 77},
	shade:  {0x34, 0xa8, 0x4a, 35},
	blue:   {0x64, 0xb7, 0xdf, 74},
	yellow: {0xf2, 0xf0, 0x75, 228},
	pink:   {0xe8, 0x78, 0xb4, 211},
	eye:    {0x1c, 0x1c, 0x1c, 234},
	glint:  {0xff, 0xff, 0xff, 231},
	mouth:  {0xe8, 0x78, 0xb4, 211},
}

// silhouette returns k, or none for the inks of the face. Without color, the
// face is cut out of the head instead.
func (k ink) silhouette() ink {
	if k >= eye {
		return none
	}
	return k
}

func (m ColorMode) paint(k ink) string {
	p := palette[k]
	switch m {
	case TrueColor:
		return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", p.r, p.g, p.b)
	case ANSI256:
		return fmt.Sprintf("\x1b[38;5;%dm", p.ansi)
	}
	return ""
}

func (m ColorMode) paintBackground(k ink) string {
	p := palette[k]
	switch m {
	case TrueColor:
		return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", p.r, p.g, p.b)
	case ANSI256:
		return fmt.Sprintf("\x1b[48;5;%dm", p.ansi)
	}
	return ""
}

func (m ColorMode) reset() string {
	if m == NoColor {
		return ""
	}
	return "\x1b[39;49m"
}
