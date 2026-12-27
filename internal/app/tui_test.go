package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/justpranavrs/shark-tui/pkg/sharkd"
	"github.com/rivo/tview"
)

func newTestTuiApp(t *testing.T) *TuiApp {
	t.Helper()

	tuiApp := &TuiApp{
		Application: tview.NewApplication(),
	}
	tuiApp.root = tview.NewFlex()
	tuiApp.filter = ui.CreateFilterInput(nil)
	tuiApp.packetList = ui.CreatePacketList(nil, nil)
	tuiApp.details = ui.CreatePacketDetails(nil)
	tuiApp.packetBytes = ui.CreatePacketBytes()
	tuiApp.root.SetDirection(tview.FlexRow).
		AddItem(tuiApp.filter, 3, 0, false).
		AddItem(tuiApp.packetList, 0, config.PacketListProportion, true).
		AddItem(tuiApp.details, 0, config.PacketDetailsProportion, false).
		AddItem(tuiApp.packetBytes, 0, config.PacketBytesProportion, false)

	return tuiApp
}

func newTestTuiAppWithFollowers(t *testing.T, followers []sharkd.Follower) *TuiApp {
	t.Helper()

	tuiApp := newTestTuiApp(t)
	tuiApp.pages = tview.NewPages()
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.packets = []dto.Packet{
		{
			Info:      dto.PacketInfo{"1", "first"},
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
	if !tuiApp.fullscreen {
		t.Fatal("z did not enable fullscreen")
	}

	tuiApp.SetFocus(tuiApp.details)
	if !tuiApp.fullscreen {
		t.Fatal("changing focus disabled fullscreen")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.details {
		t.Fatalf("focus = %T, want details", got)
	}

	if remaining := tuiApp.handleInputCapture(z); remaining != nil {
		t.Fatal("second handleInputCapture(z) = event, want nil")
	}
	if tuiApp.fullscreen {
		t.Fatal("second z did not disable fullscreen")
	}
}
