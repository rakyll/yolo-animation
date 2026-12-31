// Command basic previews the Yolo terminal animation.
package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	yolo "github.com/rakyll/yolo-animation"
)

func main() {
	label := flag.String("label", "Running agents", "text shown while running")
	done := flag.String("done", "All 8 done", "text shown when finished")
	length := flag.Duration("for", 8*time.Second, "how long to run")
	large := flag.Bool("large", false, "draw bigger")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	style := yolo.Medium
	if *large {
		style = yolo.Large
	}
	y := yolo.Start(os.Stdout, *label, yolo.WithStyle(style))
	select {
	case <-time.After(*length):
		y.Done(*done)
	case <-ctx.Done():
		y.Stop()
		os.Exit(130)
	}
}
