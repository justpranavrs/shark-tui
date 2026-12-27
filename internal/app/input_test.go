package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/shark-tui/pkg/sharkd"
)

// TestHandlePacketListInputCapture checks the packet list shortcuts and that
// unhandled keys are returned unchanged.
func TestHandlePacketListInputCapture(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiAppWithFollowers(t, []sharkd.Follower{
		{Protocol: "TCP", Filter: "tcp.stream eq 0"},
	})
	tuiApp.packetList.Select(1, 0)

	// Should change focus to PacketDetails and return nil
	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if remaining := tuiApp.handlePacketListInputCapture(enter); remaining != nil {
		t.Fatal("handlePacketListInputCapture(Enter) = event, want nil")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.details {
		t.Fatalf("focus after Enter = %T, want details", got)
	}

	// Should create the Stream modal in root pages of tuiApp
	stream := tcell.NewEventKey(tcell.KeyRune, 'S', tcell.ModNone)
	if remaining := tuiApp.handlePacketListInputCapture(stream); remaining != nil {
		t.Fatal("handlePacketListInputCapture(S) = event, want nil")
	}
	if !tuiApp.pages.HasPage(listModalPage) {
		t.Fatal("handlePacketListInputCapture(S) did not open the follower modal")
	}

	// Should return back the original event `x`
	other := tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)
	if remaining := tuiApp.handlePacketListInputCapture(other); remaining != other {
		t.Fatal("handlePacketListInputCapture(x) did not return the original event")
	}
}
