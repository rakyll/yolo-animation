# yolo-animation

Yolo the octopus, the [Agent Substrate](https://github.com/agent-substrate/substrate)
mascot, juggling agents in your terminal. A Go package with no dependencies.

![Yolo juggling agents](demo.gif)

Preview it:

    go run ./examples/basic

Use it in a command line program:

```go
y := yolo.Start(os.Stderr, "Starting") // status text below Yolo, or "" for none
defer y.Stop()                         // erases Yolo if we return early

for i, agent := range agents {
	y.SetLabel(fmt.Sprintf("Running agent %d of %d", i+1, len(agents)))
	if err := agent.Run(); err != nil {
		return err
	}
}
y.Done("All 8 done") // replaces Yolo with a check mark and this label
```

- Don't write anything else to the terminal between `Start` and `Done` or `Stop`.
- The cursor is hidden while Yolo is running. Catch interrupts and call `Stop`
  to bring it back; see [examples/basic](examples/basic/main.go).
- If the output is not a terminal, only the labels are printed.
- `NO_COLOR` is respected, and 256-color terminals are supported.

## Full-screen programs

In a full-screen TUI such as Bubble Tea, draw frames yourself. Each one is 36
cells wide and 6 lines tall, plus one for the label if you set one:

```go
yolo.Frame{Elapsed: time.Since(start)}.Render(yolo.TrueColor)
```

## Credits

Yolo was designed by Nan Hockin for the Agent Substrate project. The logo is
licensed under Apache-2.0 or CC-BY-4.0. The animation is inspired by
[benji's terminal animals](https://x.com/benjix/status/2138485297276956802).
