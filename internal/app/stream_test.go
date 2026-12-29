package app

import (
	"reflect"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

func TestFollowerOptions(t *testing.T) {
	t.Parallel()

	input := []sharkd.Follower{
		{Protocol: "TCP", Filter: "tcp.stream eq 0"},
		{Protocol: "QUIC", Filter: ""},
		{Protocol: "HTTP/2", Filter: "http2.stream eq 1", Stream: 1, SubStream: 2},
	}
	gotFollowers, gotOptions := followerOptions(input)
	wantFollowers := []sharkd.Follower{
		{Protocol: "TCP", Filter: "tcp.stream eq 0"},
		{Protocol: "HTTP/2", Filter: "http2.stream eq 1", Stream: 1, SubStream: 2},
	}
	wantOptions := []string{
		"TCP: tcp.stream eq 0",
		"HTTP/2: http2.stream eq 1",
	}

	if !reflect.DeepEqual(gotFollowers, wantFollowers) {
		t.Fatalf("followerOptions() followers = %v, want %v", gotFollowers, wantFollowers)
	}
	if !reflect.DeepEqual(gotOptions, wantOptions) {
		t.Fatalf("followerOptions() options = %v, want %v", gotOptions, wantOptions)
	}
}

// TestShowFollowerModalAppliesSelectedFollower checks that selecting an option
// applies the filter of the matching filtered follower.
func TestShowFollowerModalAppliesSelectedFollower(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiAppWithFollowers(t, []sharkd.Follower{
		{Protocol: "QUIC", Filter: ""},
		{Protocol: "TCP", Filter: "tcp.stream eq 0"},
		{Protocol: "HTTP/2", Filter: "http2.stream eq 1"},
	})
	tuiApp.client = &sharkd.SharkdClient{}

	tuiApp.showFollowerModal(0)

	modal, ok := tuiApp.root.GetPage(listModalPage).(*ui.ListModal)
	if !ok {
		t.Fatalf("list modal page = %T, want *ui.ListModal", tuiApp.root.GetPage(listModalPage))
	}
	var list *tview.List
	modal.Focus(func(p tview.Primitive) {
		list, _ = p.(*tview.List)
	})
	if list == nil {
		t.Fatal("list modal does not contain a focused list")
	}

	// The empty-filter QUIC entry was skipped, so option 1 is HTTP/2.
	list.SetCurrentItem(1)
	list.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})

	if got, want := tuiApp.filter.DisplayFilter(), "http2.stream eq 1"; got != want {
		t.Fatalf("DisplayFilter() = %q, want %q", got, want)
	}
	if tuiApp.root.HasPage(listModalPage) {
		t.Fatal("selecting a follower did not close the modal")
	}
}
