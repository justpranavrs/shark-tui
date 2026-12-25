package app

import (
	"context"

	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/internal/events"
	"github.com/justpranavrs/shark-tui/internal/tshark"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/rivo/tview"
)

// Run creates the tview application, builds the UI components, wires their
// key events, assembles the overall layout, and runs the event loop.
func Run(ctx context.Context, filename string, displayFilter string) error {
	tuiApp := tview.NewApplication()

	// Create the main UI components.
	filter := ui.CreateFilterBox()
	packetList := ui.CreatePacketList()
	details := ui.CreatePacketDetails()
	packetBytes := ui.CreatePacketBytes()

	// Read the capture asynchronously and populate the packet list on the UI
	// goroutine when tshark finishes.
	readErr := make(chan error, 1)

	// Wire component key events and focus transitions.
	filter.SetDoneFunc(events.FilterDone(tuiApp, packetList, packetBytes, func() {
		loadPackets(ctx, tuiApp, packetList, filename, filter.GetText(), readErr)
	}))
	packetList.SetInputCapture(events.ListInputCapture(tuiApp, filter, details))
	details.SetDoneFunc(events.DetailsDone(tuiApp, packetList, packetBytes))
	packetBytes.SetDoneFunc(events.BytesDone(tuiApp, details, filter))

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

	// Load the initial capture, if one was provided.
	loadPackets(ctx, tuiApp, packetList, filename, displayFilter, readErr)

	// Set the root layout as fullscreen and register global shortcuts.
	tuiApp.SetRoot(rootLayout, true)
	tuiApp.SetInputCapture(events.InputCapture(tuiApp, filter))

	// Run the application.
	if err := tuiApp.Run(); err != nil {
		return err
	}

	select {
	case err := <-readErr:
		return err
	default:
		return nil
	}
}

// loadPackets reads the capture asynchronously and updates the packet list on
// the UI goroutine. Read errors are sent on readErr and stop the UI so Run can
// return them to the caller.
func loadPackets(ctx context.Context, tuiApp *tview.Application, packetList *tview.Table, filename string, displayFilter string, readErr chan<- error) {
	if filename == "" {
		return
	}

	tshark.ReadPacketsAsync(ctx, filename, displayFilter, func(packets []dto.Packet, err error) {
		if err != nil {
			readErr <- err
			tuiApp.QueueUpdateDraw(func() {
				tuiApp.Stop()
			})
			return
		}

		tuiApp.QueueUpdateDraw(func() {
			ui.PopulatePacketList(packetList, packets)
		})
	})
}
