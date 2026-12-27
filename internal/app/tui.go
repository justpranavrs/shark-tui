package app

import (
	"context"
	"fmt"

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

	// fullscreen reports whether the focused pane fills the root layout.
	fullscreen bool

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
	tuiApp.details = ui.CreatePacketDetails(tuiApp.handleDetailsInputCapture)
	tuiApp.details.SetChangedFunc(func(node *tview.TreeNode) {
		tuiApp.packetBytes.Highlight(tuiApp.details.HighlightForNode(node))
	})
	tuiApp.packetList = ui.CreatePacketList(tuiApp.handlePacketListInputCapture, tuiApp.onSelectChange)

	// Applying a filter starts a fresh load from the first matching frame.
	tuiApp.filter = ui.CreateFilterInput(func() {
		tuiApp.LoadPackets(-1)
	})
	// Set the initial filter text provided by the CLI option.
	tuiApp.filter.SetDisplayFilter(displayFilter)

	return tuiApp, nil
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
	if t.fullscreen {
		t.applyFullscreenLayout(p)
		return t.Application.SetFocus(p)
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

// toggleFullscreen toggles whether the focused pane fills the root layout.
func (t *TuiApp) toggleFullscreen() {
	if t.root == nil {
		return
	}
	t.fullscreen = !t.fullscreen
	if t.fullscreen {
		t.applyFullscreenLayout(t.GetFocus())
		return
	}
	t.applyNormalLayout(t.GetFocus())
}

// applyFullscreenLayout expands the given pane and collapses the other packet
// panes. The filter input is deliberately left out of the resizing so it keeps
// its fixed height and stays visible while a packet pane is fullscreen.
func (t *TuiApp) applyFullscreenLayout(focus tview.Primitive) {
	if t.root == nil {
		return
	}

	if focus == t.filter {
		// The filter input is not a fullscreen pane. When focus moves to it,
		// leave the previously fullscreen packet pane expanded as-is.
		return
	}
	for _, pane := range []tview.Primitive{t.packetList, t.details, t.packetBytes} {
		if pane == focus {
			t.root.ResizeItem(pane, 0, 1)
		} else {
			t.root.ResizeItem(pane, 0, 0)
		}
	}
}

// applyNormalLayout restores the root layout proportions with the given pane
// focused. The filter input is not resized because it always keeps its fixed
// height in both normal and fullscreen layouts.
func (t *TuiApp) applyNormalLayout(focus tview.Primitive) {
	if t.root == nil {
		return
	}

	if !config.ExpandFocusedSidePanel {
		t.root.ResizeItem(t.packetList, 0, config.PacketListProportion)
		t.root.ResizeItem(t.details, 0, config.PacketDetailsProportion)
		t.root.ResizeItem(t.packetBytes, 0, config.PacketBytesProportion)
	} else {
		for _, pane := range []tview.Primitive{t.packetList, t.details, t.packetBytes} {
			if pane == focus {
				t.root.ResizeItem(pane, 0, config.ExpandSidePanelWeight)
			} else {
				t.root.ResizeItem(pane, 0, 1)
			}
		}
	}
}
