package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/ui"
	"github.com/rivo/tview"
)

// TestCommandModalClosesWhenCleared verifies that ':' opens the command modal
// and that clearing its text removes the page and restores focus.
func TestCommandModalClosesWhenCleared(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)

	colon := tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone)
	if remaining := tuiApp.handleInputCapture(colon); remaining != nil {
		t.Fatal("handleInputCapture(:) = event, want nil")
	}
	if !tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("handleInputCapture(:) did not open the command modal")
	}

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	modal.Input().SetText("w")
	if !tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("non-empty command text closed the command modal")
	}

	modal.Input().SetText("")
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("clearing command text did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}

// TestCommandModalClosesOnEscape verifies that Escape closes the command modal
// and restores focus.
func TestCommandModalClosesOnEscape(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)

	colon := tcell.NewEventKey(tcell.KeyRune, ':', tcell.ModNone)
	if remaining := tuiApp.handleInputCapture(colon); remaining != nil {
		t.Fatal("handleInputCapture(:) = event, want nil")
	}
	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	// The root's Focus delegate focuses the new top page in the running app;
	// simulate that here since the test root is not attached to the app.
	tuiApp.Application.SetFocus(modal)

	escape := tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	modal.InputHandler()(escape, func(tview.Primitive) {})
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Escape did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}

// TestCommandModalExecutesFullscreenCommand verifies that Enter executes the
// matching :fullscreen command from a unique prefix.
func TestCommandModalExecutesFullscreenCommand(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("full")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
		t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
	}
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.layout.Fullscreen {
		t.Fatal(":fullscreen did not toggle fullscreen")
	}
}

// TestCommandModalExecutesKeybindsCommand verifies that the matching
// :keybinds command opens the keybinds modal after closing the command modal.
func TestCommandModalExecutesKeybindsCommand(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("key")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	tuiApp.handleCommandModalInputCapture(enter)
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.root.HasPage(keybindsPage) {
		t.Fatal(":keybinds did not open the keybinds modal")
	}
}

// TestCommandModalUnknownCommandShowsError verifies that an unknown command
// closes the command modal and shows an error modal.
func TestCommandModalUnknownCommandShowsError(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}
	modal.Input().SetText("unknown")

	enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
	if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
		t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
	}
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Enter did not close the command modal")
	}
	if !tuiApp.root.HasPage(errorPage) {
		t.Fatal("unknown command did not open the error modal")
	}
}

// TestCommandModalClosesOnBackspaceWhenEmpty verifies that Backspace on empty
// command text closes the command modal and restores focus.
func TestCommandModalClosesOnBackspaceWhenEmpty(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.SetFocus(tuiApp.packetList)
	tuiApp.showCommandModal()

	modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
	}

	backspace := tcell.NewEventKey(tcell.KeyBackspace, 0, tcell.ModNone)
	modal.Input().InputHandler()(backspace, func(tview.Primitive) {})
	if tuiApp.root.HasPage(commandModalPage) {
		t.Fatal("Backspace on empty command did not close the command modal")
	}
	if got := tuiApp.GetFocus(); got != tuiApp.packetList {
		t.Fatalf("focus after closing command modal = %T, want packet list", got)
	}
}
