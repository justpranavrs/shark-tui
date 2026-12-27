package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

// newTestTuiApp returns a TuiApp with the widgets and layout wired up, without
// starting sharkd or the event loop.
func newTestTuiApp(t *testing.T) *TuiApp {
	t.Helper()

	tuiApp := &TuiApp{
		Application: tview.NewApplication(),
	}
	tuiApp.filter = ui.CreateFilterInput(nil)
	tuiApp.packetList = ui.CreatePacketList(nil, nil)
	tuiApp.details = ui.CreatePacketDetails(nil)
	tuiApp.packetBytes = ui.CreatePacketBytes()

	// The body holds the packet panes and is rebuilt on layout changes.
	tuiApp.body = tview.NewFlex()

	// The filter input sits above the body and is not part of any layout.
	tuiApp.flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tuiApp.filter, 3, 0, false).
		AddItem(tuiApp.body, 0, 1, true)

	// The root shows modals on top of the main layout.
	tuiApp.root = tview.NewPages().AddPage("main", tuiApp.flex, true, true)

	// Tab and Enter in the filter return to this pane.
	tuiApp.previousPane = tuiApp.packetList

	// Place the panes the same way the application does at startup.
	tuiApp.setLayout(dto.Layout{
		Arrangement: dto.ArrangementStacked,
		Main:        tuiApp.packetList,
		Fullscreen:  false,
	})

	return tuiApp
}

// newTestTuiAppWithFollowers returns a test TuiApp whose packet list holds a
// single packet with the given followers, with the packet list focused.
func newTestTuiAppWithFollowers(t *testing.T, followers []sharkd.Follower) *TuiApp {
	t.Helper()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)

	// One packet is enough to open the follower picker from the list.
	tuiApp.packets = []dto.Packet{
		{
			Info:      sharkd.Frame{Columns: []string{"1", "first"}},
			Followers: followers,
		},
	}
	tuiApp.packetList.Populate(tuiApp.packets, []string{"No.", "Info"})

	return tuiApp
}

func TestSetFocusChangesFocus(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	panes := []tview.Primitive{
		tuiApp.filter,
		tuiApp.packetList,
		tuiApp.details,
		tuiApp.packetBytes,
	}

	for _, pane := range panes {
		tuiApp.SetFocus(pane)
		if got := tuiApp.GetFocus(); got != pane {
			t.Fatalf("SetFocus(%T) left focus on %T, want %T", pane, got, pane)
		}
	}
}

func TestToggleFullscreen(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)

	z := tcell.NewEventKey(tcell.KeyRune, 'z', tcell.ModNone)
	if remaining := tuiApp.handleInputCapture(z); remaining != nil {
		t.Fatal("handleInputCapture(z) = event, want nil")
	}
	if !tuiApp.layout.Fullscreen {
		t.Fatal("z did not enable fullscreen")
	}

	tuiApp.SetFocus(tuiApp.details)
	if !tuiApp.layout.Fullscreen {
		t.Fatal("changing focus disabled fullscreen")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.details {
		t.Fatalf("focus = %T, want details", got)
	}

	if remaining := tuiApp.handleInputCapture(z); remaining != nil {
		t.Fatal("second handleInputCapture(z) = event, want nil")
	}
	if tuiApp.layout.Fullscreen {
		t.Fatal("second z did not disable fullscreen")
	}
}
