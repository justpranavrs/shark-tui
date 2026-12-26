package app

import (
	"testing"

	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/ui"
	"github.com/rivo/tview"
)

func newTestTuiApp() *TuiApp {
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

func TestSetFocusChangesFocus(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp()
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
