package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// TestHandleInputCaptureIgnoresQuestionWhileFilterFocused ensures ? remains
// available for typing display filters instead of opening the keybinds modal.
func TestHandleInputCaptureIgnoresQuestionWhileFilterFocused(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.pages = tview.NewPages()
	tuiApp.SetFocus(tuiApp.filter)

	question := tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone)
	if remaining := tuiApp.handleInputCapture(question); remaining != question {
		t.Fatal("handleInputCapture(?) did not return the original event")
	}
	if tuiApp.pages.HasPage(keybindsPage) {
		t.Fatal("handleInputCapture(?) opened the keybinds modal while filter was focused")
	}
}

// TestKeybindsModalClosesOnQ verifies the grid input capture closes the modal
// on q and restores the previously focused pane.
func TestKeybindsModalClosesOnQ(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiAppWithFollowers(t, nil)
	// Open the modal from the packet list.
	question := tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone)
	if remaining := tuiApp.handleInputCapture(question); remaining != nil {
		t.Fatal("handleInputCapture(?) = event, want nil")
	}

	grid, ok := tuiApp.pages.GetPage(keybindsPage).(*tview.Grid)
	if !ok {
		t.Fatalf("keybinds page = %T, want *tview.Grid", tuiApp.pages.GetPage(keybindsPage))
	}
	// Send q through the grid handler, as the application does for modal keys.
	grid.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone), func(tview.Primitive) {})
	if tuiApp.pages.HasPage(keybindsPage) {
		t.Fatal("q did not close the keybinds modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing modal = %T, want packet list", got)
	}
}
