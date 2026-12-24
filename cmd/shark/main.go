package main

import (
	"context"
	"fmt"
	"os"

	"github.com/justpranavrs/shark-tui/internal/cli"
	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/events"
	"github.com/justpranavrs/shark-tui/internal/tshark"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/rivo/tview"
)

// main is the entrypoint of shark. It parses CLI flags and either prints
// help/version information or launches the TUI application.
func main() {
	options, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "shark: %v\n", err)
		cli.PrintUsage(os.Stderr)
		os.Exit(1)
	}

	switch {
	case options.ShowHelp:
		cli.PrintUsage(os.Stdout)
		return
	case options.ShowVersion:
		cli.PrintVersion(os.Stdout)
		return
	}

	if err := runApp(options.ReadFile); err != nil {
		fmt.Fprintf(os.Stderr, "shark: %v\n", err)
		os.Exit(1)
	}
}

// runApp creates the tview application, builds the UI components, wires
// their key events, assembles the overall layout, and runs the event loop.
func runApp(filename string) error {
	app := tview.NewApplication()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create the main UI components.
	filter := ui.CreateFilterBox()
	packetList := ui.CreatePacketList()
	details := ui.CreatePacketDetails()
	packetBytes := ui.CreatePacketBytes()

	// Wire component key events and focus transitions.
	filter.SetDoneFunc(events.FilterDone(app, packetList))
	packetList.SetInputCapture(events.ListInputCapture(app, details))
	details.SetDoneFunc(events.DetailsDone(app, packetBytes))
	packetBytes.SetDoneFunc(events.BytesDone(app, filter))

	// Arrange the bottom panes side by side using the configured proportions.
	bottomPanels := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(details, 0, config.PacketDetailsProportion, false).
		AddItem(packetBytes, 0, config.PacketBytesProportion, false)

	// Stack header, filter, packet list, and bottom panels vertically.
	// The packet list receives initial focus when the root layout is focused.
	rootLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(ui.CreateHeader(), 1, 0, false).
		AddItem(filter, 3, 0, false).
		AddItem(packetList, 0, 1, true).
		AddItem(bottomPanels, 0, 1, false)

	// Read the capture asynchronously and populate the packet list on the UI
	// goroutine when tshark finishes. If reading fails, stop the UI and return
	// the error to main so it is printed to stderr.
	var readErr <-chan error
	if filename != "" {
		errCh := make(chan error, 1)
		readErr = errCh
		go func() {
			result := <-tshark.ReadPacketsAsync(ctx, filename)
			if result.Err != nil {
				errCh <- result.Err
				app.QueueUpdateDraw(func() {
					app.Stop()
				})
				return
			}
			app.QueueUpdateDraw(func() {
				ui.PopulatePacketList(packetList, result.Packets)
			})
		}()
	}

	// Set the root layout as fullscreen and register global shortcuts.
	app.SetRoot(rootLayout, true)
	app.SetInputCapture(events.InputCapture(app, filter))

	// Run the application.
	if err := app.Run(); err != nil {
		panic(err)
	}

	if readErr != nil {
		select {
		case err := <-readErr:
			return err
		default:
		}
	}

	return nil
}
