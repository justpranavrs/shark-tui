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

	// terminal ui widgets of the application
	root        *tview.Flex
	pages       *tview.Pages
	filter      *ui.FilterInput
	packetList  *ui.PacketList
	details     *ui.PacketDetails
	packetBytes *ui.PacketBytes

	packets []dto.Packet
	// offset is the number of matching frames before the loaded window.
	offset int
	// isLoading reports whether a packet window load is in flight.
	isLoading bool
	// filterCount is incremented on each fresh load so responses from
	// previous filters or windows can be discarded.
	filterCount int

	client *sharkd.SharkdClient
}

// NewTuiApplication creates the tview application, starts sharkd, loads the
// capture file, and caches file metadata.
func NewTuiApplication(ctx context.Context, filename, displayFilter string) (*TuiApp, error) {
	client, err := sharkd.NewSharkdClient(ctx)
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
	tuiApp.details.SetInputCapture(tuiApp.handleDetailsInputCapture)
	tuiApp.packetList = ui.CreatePacketList(func() {
		tuiApp.SetFocus(tuiApp.details)
	}, tuiApp.onSelectChange)

	// Applying a filter starts a fresh load from the first matching frame.
	tuiApp.filter = ui.CreateFilterInput(func() {
		tuiApp.LoadPackets(-1)
	})
	// Set the initial filter text provided by the CLI option.
	tuiApp.filter.SetDisplayFilter(displayFilter)

	return tuiApp, nil
}

// LoadPackets reads the capture asynchronously and populates the packet list on
// the UI goroutine. The index is the current packet index in the loaded window.
// An index of -1 requests a fresh load of the first window, typically after applying a new display filter.
// Otherwise, a new window is loaded only when the selection enters the prefetch zone at
// either end of the current window.
func (t *TuiApp) LoadPackets(index int) {
	filename := t.client.Filename()
	if filename == "" {
		return
	}

	// Window shifts load PacketListKeepRows rows on the opposite side of the
	// selection; a fresh load fetches the whole window.
	var skip int
	var scrollDown bool
	limit := config.PacketListKeepRows

	if index == -1 {
		// Replace the window with the first PacketListWindowRows matching frames and invalidate
		// any responses from previously issued loads.
		skip = 0
		limit = config.PacketListWindowRows
		t.filterCount++
	} else {
		if index-config.PacketListPrefetchRows < 0 {
			// Selection is near the top: load a window above the current one.
			skip = t.offset - config.PacketListKeepRows
			if skip < 0 {
				// Fewer than KeepRows matching frames precede the window, so
				// fetch all of them starting from the first match.
				skip = 0
				limit = t.offset
			}
			scrollDown = false
		} else if index+config.PacketListPrefetchRows >= config.PacketListWindowRows {
			// Selection is near the bottom: load the window directly after
			// the currently cached frames.
			skip = t.offset + len(t.packets)
			scrollDown = true
		} else {
			// Still in the middle of the window; nothing to load yet.
			return
		}
	}

	// There are no matching frames before the first window.
	if limit == 0 {
		return
	}

	// Window shifts are serialized, while a fresh load may supersede one.
	if index != -1 && t.isLoading {
		return
	}
	t.isLoading = true

	// Capture the current filter generation; responses from an older load are
	// dropped on the UI goroutine when they arrive.
	currFilterCount := t.filterCount

	backend.ReadPacketsAsync(t.ctx, t.client, t.filter.DisplayFilter(), skip, limit, func(packets []dto.Packet, err error) {
		if err != nil {
			t.QueueUpdateDraw(func() {
				// Ignore errors from a superseded filter or window load; the
				// active load owns isLoading and will clear it.
				if currFilterCount < t.filterCount {
					return
				}
				t.showErrorModal(err)
				t.isLoading = false
			})
			return
		}

		t.QueueUpdateDraw(func() {
			// Do not apply results from a superseded filter or window load.
			if currFilterCount < t.filterCount {
				return
			}
			// Table rows start at 1 because row 0 is the header.
			selectedIndex, _ := t.packetList.GetSelection()

			if index == -1 {
				// The table starts in track-end mode while empty, which would
				// hide the header row once packets are added. Scroll back to
				// the first row on a fresh load.
				t.packetList.ScrollToBeginning()
				t.offset = 0
				t.packets = packets
				selectedIndex = 1
			} else {
				// Shift the cached window by the number of frames actually
				// returned, and move the selection in the opposite direction
				// so it stays on the same packet.
				numPackets := len(t.packets)
				shiftPackets := len(packets)

				if scrollDown {
					// Drop the top rows and append the newly loaded rows.
					copy(t.packets, t.packets[shiftPackets:])
					copy(t.packets[numPackets-shiftPackets:], packets)
					t.offset += shiftPackets
					selectedIndex -= shiftPackets
				} else {
					// Prepend the newly loaded rows and drop the bottom rows.
					copy(t.packets[shiftPackets:], t.packets[:numPackets-shiftPackets])
					copy(t.packets[:shiftPackets], packets)
					t.offset -= shiftPackets
					selectedIndex += shiftPackets
				}
			}

			t.packetList.Populate(t.packets, t.client.Columns())
			if len(t.packets) > 0 {
				// Restore the selection, adjusted for the window shift.
				t.packetList.Select(selectedIndex, 0)
			} else {
				t.details.Clear()
				t.packetBytes.Clear()
			}
			t.SetFocus(t.packetList)
			t.isLoading = false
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

// handleDetailsInputCapture handles keys pressed while the packet details pane
// is focused.
func (t *TuiApp) handleDetailsInputCapture(event *tcell.EventKey) *tcell.EventKey {
	if event.Rune() != 'F' {
		return event
	}

	filter := t.details.CurrentFilter()
	if filter == "" {
		return event
	}

	t.filter.SetDisplayFilter(filter)
	t.LoadPackets(-1)

	return nil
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

	// Load another window if the selection entered the prefetch zone.
	t.LoadPackets(index)

	packet := t.packets[index]
	t.details.Populate(packet.Details)
	t.packetBytes.Populate(packet.Bytes)
}
