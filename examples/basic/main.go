// Command basic shows Yolo while pretending to work.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	yolo "github.com/rakyll/yolo-animation"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	y := yolo.Start(os.Stdout, "")
	select {
	case <-time.After(8 * time.Second): // do the work
		y.Done("All done")
	case <-ctx.Done():
		y.Stop() // erases Yolo and brings the cursor back
		os.Exit(130)
	}
}
