package yolo

import (
	"bytes"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

func TestFrameSize(t *testing.T) {
	escapes := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for _, style := range []Style{Medium, Large} {
		width, height := style.Size()
		for _, mode := range []ColorMode{NoColor, ANSI256, TrueColor} {
			for ms := 0; ms < 10000; ms += 40 {
				f := Frame{Style: style, Label: "a\nb", Elapsed: time.Duration(ms) * time.Millisecond}
				out := f.Render(mode)
				if mode != NoColor {
					out = escapes.ReplaceAllString(out, "")
				}
				lines := strings.Split(out, "\n")
				if len(lines) != height+1 {
					t.Fatalf("%dms: got %d lines, want %d", ms, len(lines), height+1)
				}
				for _, l := range lines[1:] {
					if n := utf8.RuneCountInString(l); n != width {
						t.Fatalf("%dms: got width %d, want %d", ms, n, width)
					}
				}
			}
		}
	}
}

func TestNonTerminalWritesLabelsOnly(t *testing.T) {
	var b bytes.Buffer
	a := Start(&b, "one")
	a.SetLabel("one")
	a.SetLabel("two")
	a.Done("three")
	a.Stop()
	a.SetLabel("late")
	if got, want := b.String(), "one\ntwo\n✔ three\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestConcurrentUse(t *testing.T) {
	var b bytes.Buffer
	a := Start(&b, "start")
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			a.SetLabel(strings.Repeat("x", i))
			a.Stop()
		})
	}
	wg.Wait()
}

func ExampleStart() {
	var out bytes.Buffer // usually os.Stderr
	y := Start(&out, "Running agents")
	defer y.Stop()
	// ... run the agents ...
	y.Done("All 8 done")
}
