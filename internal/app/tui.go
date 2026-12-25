package app

import (
	"context"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/internal/tshark"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/rivo/tview"
)

// Default layout proportions for the bottom panes.
const (
	// PacketDetailsProportion is the default flex proportion for the packet details pane.
	PacketDetailsProportion = 60
	// PacketBytesProportion is the default flex proportion for the packet bytes pane.
	PacketBytesProportion = 40
)

// TuiApp is the root of the application. It owns the application context, the
// UI widgets, the error channel for background work, and the capture filename.
type TuiApp struct {
	*tview.Application

	ctx         context.Context
	filter      *ui.FilterInput
	packetList  *ui.PacketList
	details     *ui.PacketDetails
	packetBytes *ui.PacketBytes
	packets     []dto.Packet
	errCh       chan error
	filename    string
}

// NewTuiApplication creates the tview application and its UI widgets.
func NewTuiApplication(ctx context.Context, filename string) *TuiApp {
	tuiApp := &TuiApp{
		Application: tview.NewApplication(),
		ctx:         ctx,
		errCh:       make(chan error, 1),
		filename:    filename,
	}

	tuiApp.details = ui.CreatePacketDetails()
	tuiApp.packetBytes = ui.CreatePacketBytes()
	tuiApp.packetList = ui.CreatePacketList(func() {
		tuiApp.SetFocus(tuiApp.details)
	}, tuiApp.onSelectChange)
	tuiApp.filter = ui.CreateFilterInput(func() {
		tuiApp.LoadPackets(tuiApp.filter.DisplayFilter())
		tuiApp.SetFocus(tuiApp.packetList)
	})

	return tuiApp
}

// LoadPackets reads the capture asynchronously using the given display filter
// and populates the packet list on the UI goroutine.
func (t *TuiApp) LoadPackets(displayFilter string) {
	if t.filename == "" {
		return
	}

	tshark.ReadPacketsAsync(t.ctx, t.filename, displayFilter, func(packets []dto.Packet, err error) {
		if err != nil {
			t.errCh <- err
			t.QueueUpdateDraw(func() {
				t.Stop()
			})
			return
		}

		t.QueueUpdateDraw(func() {
			t.packets = packets
			t.packetList.Populate(packets)
			if len(packets) > 0 {
				// Select the first packet row below the header.
				t.packetList.Select(1, 0)
			}
		})
	})
}

// Run wires the root layout and global input capture, then runs the event
// loop and returns any backend error collected while it was running.
func (t *TuiApp) Run() error {
	// Arrange the bottom panes side by side using the configured proportions.
	bottomPanels := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(t.details, 0, PacketDetailsProportion, false).
		AddItem(t.packetBytes, 0, PacketBytesProportion, false)

	// Stack filter, packet list, and bottom panels vertically.
	// The packet list receives initial focus when the root layout is focused.
	rootLayout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(t.filter, 3, 0, false).
		AddItem(t.packetList, 0, 1, true).
		AddItem(bottomPanels, 0, 1, false)

	// Set the root layout as fullscreen and register global shortcuts.
	t.SetRoot(rootLayout, true)
	t.SetInputCapture(t.handleInputCapture)

	// Run the application.
	if err := t.Application.Run(); err != nil {
		return err
	}

	select {
	case err := <-t.errCh:
		return err
	default:
		return nil
	}
}

// handleInputCapture handles application-wide key presses.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyTab:
		switch t.GetFocus() {
		case t.filter:
			t.SetFocus(t.packetList)
		case t.packetList:
			t.SetFocus(t.details)
		case t.details:
			t.SetFocus(t.packetBytes)
		case t.packetBytes:
			t.SetFocus(t.filter)
		}
		return nil
	case tcell.KeyBacktab:
		switch t.GetFocus() {
		case t.filter:
			t.SetFocus(t.packetBytes)
		case t.packetList:
			t.SetFocus(t.filter)
		case t.details:
			t.SetFocus(t.packetList)
		case t.packetBytes:
			t.SetFocus(t.details)
		}
		return nil
	}

	// While the filter input is focused, let all keys through for typing.
	if t.GetFocus() == t.filter {
		return event
	}

	switch event.Rune() {
	case 'q':
		// q quits the application.
		t.Stop()
	case '/':
		// / focuses the filter input.
		t.SetFocus(t.filter)
	case '1':
		// 1 focuses the 'Packets List' pane.
		t.SetFocus(t.packetList)
	case '2':
		// 2 focuses the 'Packets Details' pane.
		t.SetFocus(t.details)
	case '3':
		// 3 focuses the 'Packets Bytes' pane.
		t.SetFocus(t.packetBytes)
	default:
		return event
	}

	return nil
}

// onSelectChange updates the packet details and bytes panes for the selected
// packet.
func (t *TuiApp) onSelectChange(index int) {
	if index < 0 || index >= len(t.packets) {
		return
	}

	packet := t.packets[index]
	t.details.Populate(packet.Details)
	t.packetBytes.Populate(packet.Bytes)
}
