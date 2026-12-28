package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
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
	if !tuiApp.root.HasPage(listModalPage) {
		t.Fatal("handlePacketListInputCapture(S) did not open the follower modal")
	}

	// Should return back the original event `x`
	other := tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)
	if remaining := tuiApp.handlePacketListInputCapture(other); remaining != other {
		t.Fatal("handlePacketListInputCapture(x) did not return the original event")
	}
}

// TestHandleDetailsInputCaptureAddsColumn checks that C adds the selected
// detail field as a custom packet list column.
func TestHandleDetailsInputCaptureAddsColumn(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.client = &sharkd.SharkdClient{}
	tuiApp.details.Populate([]sharkd.FrameTreeNode{{
		Label:     "Source Port: 80",
		FieldName: "tcp.srcport",
	}})

	addColumn := tcell.NewEventKey(tcell.KeyRune, 'C', tcell.ModNone)
	if remaining := tuiApp.handleDetailsInputCapture(addColumn); remaining != nil {
		t.Fatal("handleDetailsInputCapture(C) = event, want nil")
	}

	titles := tuiApp.columns.titles()
	if len(titles) != 1 || titles[0] != "(tcp.srcport)" {
		t.Fatalf("column titles = %v, want [(tcp.srcport)]", titles)
	}
	columns, err := tuiApp.columns.frameRequestColumns()
	if err != nil {
		t.Fatalf("frameRequestColumns() error = %v", err)
	}
	want := sharkd.FrameColumn{Custom: "tcp.srcport:0"}
	if len(columns) != 1 || columns[0] != want {
		t.Fatalf("frame columns = %#v, want [%#v]", columns, want)
	}
}
