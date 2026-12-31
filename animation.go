package yolo

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const frameTime = time.Second / 24

// Animation is a running animation. Its methods are safe for concurrent use.
type Animation struct {
	w     io.Writer
	live  bool // w is a terminal that can be redrawn
	mode  ColorMode
	style Style
	start time.Time

	drawn int // lines on screen; used by loop, then by end

	mu    sync.Mutex
	label string

	once    sync.Once
	stop    chan struct{}
	stopped chan struct{}
}

// Option configures an [Animation].
type Option func(*Animation)

// WithStyle sets the drawing style. The default is [Medium].
func WithStyle(s Style) Option {
	return func(a *Animation) { a.style = s }
}

// Start begins animating on w and returns immediately. Call [Animation.Done]
// or [Animation.Stop] to end it, and write nothing else to the terminal until
// then.
//
// The label is shown above Yolo, and can be empty. If w is not a terminal, only
// the labels are written, one per line.
//
// The cursor is hidden while Yolo is on screen. Start does not handle signals,
// so a program that can be interrupted should catch the signal and call Stop.
func Start(w io.Writer, label string, opts ...Option) *Animation {
	a := &Animation{
		w:       w,
		live:    isTerminal(w),
		mode:    DetectColorMode(),
		start:   time.Now(),
		label:   label,
		stop:    make(chan struct{}),
		stopped: make(chan struct{}),
	}
	for _, opt := range opts {
		opt(a)
	}
	if !a.live {
		if label != "" {
			fmt.Fprintln(w, oneLine(label))
		}
		close(a.stopped)
		return a
	}
	// Hide the cursor and turn off line wrapping, so that a label wider than
	// the terminal is cut off instead of breaking the redraw.
	io.WriteString(w, "\x1b[?25l\x1b[?7l")
	a.redraw(a.frame())
	go a.loop()
	return a
}

// SetLabel changes the text shown above Yolo. An empty label removes it.
func (a *Animation) SetLabel(label string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	changed := a.label != label
	a.label = label
	if changed && label != "" && !a.live && !a.ended() {
		fmt.Fprintln(a.w, oneLine(label))
	}
}

// Done ends the animation and replaces it with a check mark and the given
// label. It does nothing if the animation has already ended.
func (a *Animation) Done(label string) {
	a.once.Do(func() {
		a.end()
		check := "✔ "
		if a.live {
			check = a.mode.paint(body) + "✔" + a.mode.reset() + " "
		}
		fmt.Fprintln(a.w, check+oneLine(label))
	})
}

// Stop ends the animation and erases it. It does nothing if the animation has
// already ended, so it is safe to defer alongside a call to Done.
func (a *Animation) Stop() {
	a.once.Do(a.end)
}

// end stops the redraw loop, waits for it, and erases Yolo. Holding the lock
// while closing keeps SetLabel from writing afterwards.
func (a *Animation) end() {
	a.mu.Lock()
	close(a.stop)
	a.mu.Unlock()
	<-a.stopped
	if a.live {
		// Also turn line wrapping and the cursor back on.
		fmt.Fprintf(a.w, "\x1b[%dA\r\x1b[J\x1b[?7h\x1b[?25h", a.drawn)
	}
}

func (a *Animation) ended() bool {
	select {
	case <-a.stop:
		return true
	default:
		return false
	}
}

func (a *Animation) loop() {
	defer close(a.stopped)
	tick := time.NewTicker(frameTime)
	defer tick.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-tick.C:
			a.redraw(a.frame())
		}
	}
}

func (a *Animation) frame() string {
	a.mu.Lock()
	label := a.label
	a.mu.Unlock()
	return Frame{Style: a.style, Label: label, Elapsed: time.Since(a.start)}.Render(a.mode)
}

// redraw replaces the previous frame in a single synchronized write, which
// avoids tearing on terminals that support it.
func (a *Animation) redraw(frame string) {
	up := ""
	if a.drawn > 0 {
		up = fmt.Sprintf("\x1b[%dA\r", a.drawn)
	}
	a.drawn = strings.Count(frame, "\n") + 1
	frame = strings.ReplaceAll(frame, "\n", "\x1b[K\n")
	// The final erase clears the last line of a frame that was taller.
	fmt.Fprintf(a.w, "\x1b[?2026h%s%s\x1b[K\n\x1b[J\x1b[?2026l", up, frame)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
