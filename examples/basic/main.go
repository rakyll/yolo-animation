// Command basic shows Yolo, with a status below, while pretending to work.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	yolo "github.com/rakyll/yolo-animation"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	const agents = 4
	y := yolo.Start(os.Stdout, "Starting agents")
	for i := range agents + 1 {
		if i > 0 {
			y.SetLabel(fmt.Sprintf("%d of %d agents done", i-1, agents))
		}
		select {
		case <-time.After(2 * time.Second): // do the work
		case <-ctx.Done():
			y.Stop() // erases Yolo and brings the cursor back
			os.Exit(130)
		}
	}
	y.Done("All done")
}
