package app

import (
	"context"
	"fmt"

	"github.com/justpranavrs/tfin/internal/config"
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/internal/history"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

// TuiApp is the root of the application. It owns the application context, the
// UI widgets, and the sharkd client.
type TuiApp struct {
	*tview.Application

	ctx context.Context

	// configuration for the tui application
	config config.TuiAppConfig
	// configFile is the base configuration file path passed on the command line.
	configFile string
	// filterHistory stores the recent filters used.
	filterHistory *history.History
	// profileHistory stores the recent profiles used.
	profileHistory *history.History

	// terminal ui widgets of the application

	// root is the top-level container, which shows modals above the main layout.
	root *tview.Pages
	// flex is the main layout, holding the filter input above the body.
	flex *tview.Flex
	// body holds the packet panes and is rebuilt when the layout changes.
	body *tview.Flex
	// filter is the input for the display filter.
	filter *ui.FilterInput
	// filterCheck debounces filter validity checks as the filter changes.
	filterCheck debouncer
	// filterCompletion debounces field completion requests and caches entries.
	filterCompletion filterCompletion
	// columns holds the packet list column state.
	columns appColumns
	// packetList shows the loaded window of packets as a table.
	packetList *ui.PacketList
	// details shows the protocol tree of the selected packet.
	details *ui.PacketDetails
	// packetBytes shows the raw bytes of the selected packet.
	packetBytes *ui.PacketBytes

	// layout represents the current layout of the panes in the application.
	layout dto.Layout
	// previousPane represents previously focused pane before going to input.
	previousPane tview.Primitive
	// commandPreviousFocus is the focus to restore when the command modal closes.
	commandPreviousFocus tview.Primitive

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
func NewTuiApplication(ctx context.Context, filename, displayFilter, configFile string) (*TuiApp, error) {
	appConfig, err := config.LoadTuiApplicationConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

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
	status, err := client.Status()
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("get status: %w", err)
	}
	info, err := client.Info()
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("get info: %w", err)
	}

	filterHistory, err := history.NewHistory(history.Filters)
	if err != nil {
		_ = client.Close()
		return nil, err
	}

	profileHistory, err := history.NewHistory(history.Profiles)
	if err != nil {
		_ = client.Close()
		_ = filterHistory.Close()
		return nil, err
	}
	if err := profileHistory.Append("default"); err != nil {
		_ = client.Close()
		_ = filterHistory.Close()
		_ = profileHistory.Close()
		return nil, err
	}

	tuiApp := &TuiApp{
		Application:    tview.NewApplication().EnableMouse(true),
		ctx:            ctx,
		config:         appConfig,
		configFile:     configFile,
		filterHistory:  filterHistory,
		profileHistory: profileHistory,
		columns:        newAppColumns(status.Result.ColumnInfo, info.Result.Columns, appConfig.UI.PacketList.Columns),
		client:         client,
	}

	// Create all UI components.
	tuiApp.flex = tview.NewFlex()
	tuiApp.body = tview.NewFlex()
	tuiApp.packetBytes = ui.CreatePacketBytes()
	tuiApp.details = ui.CreatePacketDetails(tuiApp.handleDetailsInputCapture)
	tuiApp.details.SetChangedFunc(func(node *tview.TreeNode) {
		tuiApp.packetBytes.Highlight(tuiApp.details.HighlightForNode(node))
	})
	tuiApp.packetList = ui.CreatePacketList(tuiApp.handlePacketListInputCapture, tuiApp.onSelectChange)

	// Applying a filter starts a fresh load from the first matching frame.
	tuiApp.filter = ui.CreateFilterInput(tuiApp.handleFilterInputCapture)

	// Set the initial filter text provided by the CLI option.
	if err := tuiApp.ApplyDisplayFilter(displayFilter); err != nil {
		_ = client.Close()
		_ = filterHistory.Close()
		_ = profileHistory.Close()
		return nil, err
	}

	tuiApp.filter.SetChangedFunc(tuiApp.onFilterChanged)
	tuiApp.filter.SetAutocompleteFunc(tuiApp.onFilterAutocomplete)
	tuiApp.filter.SetAutocompletedFunc(tuiApp.onFilterAutocompleted)

	// Default layout of the application.
	tuiApp.layout = dto.Layout{
		Arrangement: appConfig.UI.Layout.Arrangement,
		Main:        tuiApp.paneFromName(appConfig.UI.Layout.Main),
		Fullscreen:  false,
	}

	return tuiApp, nil
}

// Run wires the root layout and global input capture, then runs the event
// loop.
func (t *TuiApp) Run() error {
	defer t.Close()

	// Build the main flex of the page.
	t.flex = t.flex.SetDirection(tview.FlexRow).
		AddItem(t.filter, 3, 0, false).
		AddItem(t.body, 0, 1, true)

	// Set the root layout as fullscreen and register global shortcuts.
	t.root = tview.NewPages().AddPage("main", t.flex, true, true)
	t.SetRoot(t.root, true)
	t.SetInputCapture(t.handleInputCapture)

	// Set the initial focus to the packet list.
	// Call with application to set the initial focus for layout.
	// Calling t.SetFocus returns a runtime error because layout would not have been built.
	t.Application.SetFocus(t.layout.Main)

	// Set the layout to the current layout
	t.setLayout(t.layout)

	// Run the application.
	return t.Application.Run()
}

// Close safely closes the application. It safely closes filter, profile history
// and sharkd client.
func (t *TuiApp) Close() {
	t.filterCheck.stop()
	t.filterCompletion.stop()

	if t.filterHistory != nil {
		_ = t.filterHistory.Close()
	}

	if t.profileHistory != nil {
		_ = t.profileHistory.Close()
	}

	if t.client != nil {
		_ = t.client.Close()
	}
}

// SetFocus gives the focus to a new primitive.
func (t *TuiApp) SetFocus(p tview.Primitive) *tview.Application {
	focus := t.GetFocus()
	if p == nil || p == focus {
		return t.Application
	}

	// If the primitive is filter input then directly give it focus.
	// No resizing is needed when filter gets focus.
	if p != t.filter {
		if t.layout.Fullscreen {
			t.applyFullscreenLayout(p)
		} else {
			t.applyNormalLayout(p, focus)
		}
	} else {
		t.previousPane = focus
	}
	return t.Application.SetFocus(p)
}
