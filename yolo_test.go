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
	for _, mode := range []ColorMode{NoColor, ANSI256, TrueColor} {
		for ms := 0; ms < 10000; ms += 40 {
			f := Frame{Label: "a\nb", Elapsed: time.Duration(ms) * time.Millisecond}
			out := f.Render(mode)
			if mode != NoColor {
				out = escapes.ReplaceAllString(out, "")
			}
			lines := strings.Split(out, "\n")
			if len(lines) != Height+1 {
				t.Fatalf("%dms: got %d lines, want %d", ms, len(lines), Height+1)
			}
			if got := strings.TrimLeft(lines[Height], " "); got != "a b" {
				t.Fatalf("%dms: got label %q, want %q", ms, got, "a b")
			}
			for _, l := range lines[:Height] {
				if n := utf8.RuneCountInString(l); n != Width {
					t.Fatalf("%dms: got width %d, want %d", ms, n, Width)
				}
			}
		}
	}
}

func TestTrim(t *testing.T) {
	fits := strings.Repeat("é", Width)
	for _, tt := range []struct{ in, want string }{
		{"", ""},
		{"short", "short"},
		{fits, fits},
		{fits + "é", strings.Repeat("é", Width-3) + "..."},
		{strings.Repeat("a", Width-4) + " bcdef", strings.Repeat("a", Width-4) + "..."},
	} {
		if got := trim(tt.in); got != tt.want {
			t.Errorf("trim(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCenter(t *testing.T) {
	for _, tt := range []struct {
		n, indent int
	}{{1, 18}, {2, 17}, {Width - 1, 1}, {Width, 0}, {Width + 1, 0}, {Width + 50, 0}} {
		s := strings.Repeat("é", tt.n)
		if got, want := center(s), strings.Repeat(" ", tt.indent)+s; got != want {
			t.Errorf("%d runes: got %q, want %q", tt.n, got, want)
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

func TestNoLabel(t *testing.T) {
	var b bytes.Buffer
	Start(&b, "").Done("done")
	if got, want := b.String(), "✔ done\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := strings.Count(Frame{}.Render(NoColor), "\n") + 1; got != Height {
		t.Errorf("got %d lines without a label, want %d", got, Height)
	}
}

// The cursor must move up by the number of lines drawn before, even as the
// label comes and goes.
func TestRedrawTracksHeight(t *testing.T) {
	var b bytes.Buffer
	a := &Animation{w: &b}
	for _, step := range []struct{ frame, up string }{
		{"1\n2", ""},
		{"label\n1\n2", "\x1b[2A"},
		{"1\n2", "\x1b[3A"},
		{"1\n2", "\x1b[2A"},
	} {
		b.Reset()
		a.redraw(step.frame)
		if !strings.HasPrefix(b.String(), "\x1b[?2026h"+step.up) {
			t.Errorf("got %q, want it to move up with %q", b.String(), step.up)
		}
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
