package app

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/shark-tui/internal/backend"
	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/justpranavrs/shark-tui/pkg/sharkd"
	"github.com/rivo/tview"
)

// TuiApp is the root of the application. It owns the application context, the
// UI widgets, and the sharkd client.
type TuiApp struct {
	*tview.Application

	ctx context.Context

	// UI widgets of the application
	root        *tview.Flex
	pages       *tview.Pages
	filter      *ui.FilterInput
	packetList  *ui.PacketList
	details     *ui.PacketDetails
	packetBytes *ui.PacketBytes

	packets []dto.Packet
	client  *sharkd.SharkdClient
}

// NewTuiApplication creates the tview application, starts sharkd, loads the
// capture file, and caches file metadata.
func NewTuiApplication(ctx context.Context, filename string) (*TuiApp, error) {
	client, err := sharkd.NewSharkdClient()
	if err != nil {
		return nil, fmt.Errorf("create sharkd client: %w", err)
	}

	if filename != "" {
		if _, err := client.Load(filename); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("load file: %w", err)
		}
	}
	if _, err := client.Status(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("get status: %w", err)
	}

	tuiApp := &TuiApp{
		Application: tview.NewApplication(),
		ctx:         ctx,
		client:      client,
	}

	tuiApp.root = tview.NewFlex()
	tuiApp.packetBytes = ui.CreatePacketBytes()
	tuiApp.details = ui.CreatePacketDetails()
	tuiApp.details.SetChangedFunc(func(node *tview.TreeNode) {
		tuiApp.packetBytes.Highlight(tuiApp.details.HighlightForNode(node))
	})
	tuiApp.packetList = ui.CreatePacketList(func() {
		tuiApp.SetFocus(tuiApp.details)
	}, tuiApp.onSelectChange)
	tuiApp.filter = ui.CreateFilterInput(func() {
		tuiApp.LoadPackets(tuiApp.filter.DisplayFilter())
		tuiApp.SetFocus(tuiApp.packetList)
	})

	return tuiApp, nil
}

// LoadPackets reads the capture asynchronously using the given display filter
// and populates the packet list on the UI goroutine.
func (t *TuiApp) LoadPackets(displayFilter string) {
	filename := t.client.Filename()
	if filename == "" {
		return
	}

	backend.ReadPacketsAsync(t.ctx, t.client, displayFilter, func(packets []dto.Packet, err error) {
		if err != nil {
			t.QueueUpdateDraw(func() {
				t.showErrorModal(err)
			})
			return
		}

		t.QueueUpdateDraw(func() {
			t.packets = packets
			t.packetList.Populate(packets, t.client.Columns())
			if len(packets) > 0 {
				// Select the first packet row below the header.
				t.packetList.Select(1, 0)
			}
		})
	})
}

// Run wires the root layout and global input capture, then runs the event
// loop.
func (t *TuiApp) Run() error {
	defer func() {
		_ = t.client.Close()
	}()

	// Stack filter, packet list, and bottom panels vertically.
	// The packet list receives initial focus when the root layout is focused.
	t.root = t.root.SetDirection(tview.FlexRow).
		AddItem(t.filter, 3, 0, false)

	if !config.ExpandFocusedSidePanel {
		t.root = t.root.AddItem(t.packetList, 0, config.PacketListProportion, true).
			AddItem(t.details, 0, config.PacketDetailsProportion, false).
			AddItem(t.packetBytes, 0, config.PacketBytesProportion, false)
	} else {
		t.root = t.root.AddItem(t.packetList, 0, config.ExpandSidePanelWeight, true).
			AddItem(t.details, 0, 1, false).
			AddItem(t.packetBytes, 0, 1, false)
	}

	// Set the root layout as fullscreen and register global shortcuts.
	t.pages = tview.NewPages().AddPage("main", t.root, true, true)
	t.SetRoot(t.pages, true)
	t.SetInputCapture(t.handleInputCapture)

	// Run the application.
	return t.Application.Run()
}

// SetFocus gives the focus to a new primitive.
// All key events will be directed down hierarchy if not caught by the above parent primitives.
func (t *TuiApp) SetFocus(p tview.Primitive) *tview.Application {
	focus := t.GetFocus()
	if p == focus {
		return t.Application
	}
	if config.ExpandFocusedSidePanel {
		if p != t.filter {
			t.root.ResizeItem(p, 0, config.ExpandSidePanelWeight)
		}
		if focus != t.filter {
			t.root.ResizeItem(focus, 0, 1)
		}
	}
	return t.Application.SetFocus(p)
}

// handleInputCapture handles application-wide key presses.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let the error modal handle all keys while it is visible.
	if t.pages != nil && t.pages.HasPage("error") {
		return event
	}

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

// showErrorModal displays err in a modal dialog over the main layout.
func (t *TuiApp) showErrorModal(err error) {
	previousFocus := t.GetFocus()
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Error: %v", err)).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(int, string) {
			t.pages.RemovePage("error")
			t.Application.SetFocus(previousFocus)
		})

	t.pages.AddPage("error", modal, true, true)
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
