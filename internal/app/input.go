package app

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/ui"
)

// handleFilterInputCapture handles keys pressed while the filter is focused.
func (t *TuiApp) handleFilterInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		t.resetFilterBackground()
		t.SetFocus(t.previousPane)
		if err := t.ApplyDisplayFilter(t.filter.GetText()); err != nil {
			t.showErrorModal(err)
		}
	case tcell.KeyTab, tcell.KeyBacktab:
		if t.filterCompletion.hasEntries() {
			return event
		}
		t.resetFilterBackground()
		t.filter.SetText(t.filter.DisplayFilter())
		t.SetFocus(t.previousPane)
	// Return the Escape event back so that the default input handler handles it.
	case tcell.KeyEscape:
		t.filterCompletion.reset()
		return event
	default:
		return event
	}
	return nil
}

// handleCommandModalInputCapture handles keys pressed while the command modal is focused.
// Pressing Enter closes the modal and executes the entered command; pressing
// Backspace on empty text closes the modal like Escape.
func (t *TuiApp) handleCommandModalInputCapture(event *tcell.EventKey) *tcell.EventKey {
	if t.root == nil {
		return event
	}

	modal, ok := t.root.GetPage(commandModalPage).(*ui.CommandModal)
	if !ok {
		return event
	}

	switch event.Key() {
	case tcell.KeyEnter:
		text := modal.Input().GetText()
		t.closeCommandModal()

		args := strings.Fields(text)
		if len(args) == 0 {
			t.showErrorModal(fmt.Errorf("invalid command: %s", text))
			return nil
		}
		command, commandArgs := args[0], args[1:]

		commands := []struct {
			name string
			run  func(args []string)
		}{
			{name: "quit", run: func([]string) { t.Stop() }},
			{name: "fullscreen", run: func([]string) { t.toggleFullscreen() }},
			{name: "keybinds", run: func([]string) { t.showKeybindsModal() }},
			{name: "profiles", run: func(args []string) {
				if len(args) == 0 {
					t.ListProfiles()
					return
				}
				if len(args) != 1 {
					t.showErrorModal(fmt.Errorf("usage: profiles <profile>"))
					return
				}
				if err := t.SwitchProfile(args[0]); err != nil {
					t.showErrorModal(err)
				}
			}},
		}

		// Prefer an exact match so aliases that share a prefix remain reachable.
		selected := -1
		for i, cmd := range commands {
			if cmd.name == command {
				selected = i
				break
			}
		}

		if selected == -1 {
			var matches []int
			for i, cmd := range commands {
				if strings.HasPrefix(cmd.name, command) {
					matches = append(matches, i)
				}
			}

			switch {
			case len(matches) == 0:
				t.showErrorModal(fmt.Errorf("unknown command: %s", command))
				return nil
			case len(matches) > 1:
				names := make([]string, len(matches))
				for i, index := range matches {
					names[i] = commands[index].name
				}
				t.showErrorModal(fmt.Errorf("ambiguous command %q: matches %s", command, strings.Join(names, ", ")))
				return nil
			default:
				selected = matches[0]
			}
		}

		commands[selected].run(commandArgs)
		return nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if modal.Input().GetText() == "" {
			t.closeCommandModal()
			return nil
		}
	}

	return event
}

// handlePacketListInputCapture handles keys pressed while the packet list pane is focused.
func (t *TuiApp) handlePacketListInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		t.SetFocus(t.details)
		return nil
	}

	switch event.Rune() {
	case 'S':
		t.showSelectedFollowerModal()
		return nil
	default:
		return event
	}
}

// showSelectedFollowerModal opens the follower stream picker for the selected
// packet list row.
func (t *TuiApp) showSelectedFollowerModal() {
	// Row 0 is the header, so packet rows start at 1.
	row, _ := t.packetList.GetSelection()
	if row <= 0 {
		return
	}
	t.showFollowerModal(row - 1)
}

// handleDetailsInputCapture handles keys pressed while the packet details pane
// is focused.
func (t *TuiApp) handleDetailsInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Rune() {
	case 'F':
		t.applyDetailFilter()
	case 'f':
		t.prepareDetailFilter()
	case 'C':
		t.toggleDetailColumn()
	default:
		return event
	}

	return nil
}

// applyDetailFilter applies the selected detail field as the display filter and
// reloads packets.
func (t *TuiApp) applyDetailFilter() {
	filter := t.details.CurrentFilter()
	if filter == "" {
		return
	}

	if err := t.ApplyDisplayFilter(filter); err != nil {
		t.showErrorModal(err)
	}
	t.SetFocus(t.packetList)
}

// prepareDetailFilter opens the prepare filter menu for the selected detail
// field.
func (t *TuiApp) prepareDetailFilter() {
	filter := t.details.CurrentFilter()
	if filter == "" {
		return
	}
	t.showPrepareFilterModal(filter)
}

// toggleDetailColumn toggles the selected detail field as a custom packet list column
// and reloads the first packet window with the new column.
func (t *TuiApp) toggleDetailColumn() {
	ref := t.details.CurrentReference()
	if ref == nil || ref.FieldName == "" {
		return
	}

	if err := t.columns.toggleCustomColumn(ref.FieldName); err != nil {
		t.showErrorModal(err)
		return
	}
	t.ReloadWindow()
}

// hasModalPage reports whether any modal page is currently open.
func (t *TuiApp) hasModalPage() bool {
	if t.root == nil {
		return false
	}
	if t.root.HasPage(errorPage) {
		return true
	}
	if t.root.HasPage(listModalPage) {
		return true
	}
	if t.root.HasPage(commandModalPage) {
		return true
	}
	return t.root.HasPage(keybindsPage)
}

// handleInputCapture handles application-wide key presses.
// All key events will be directed down hierarchy if not caught by the above parent primitives.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let modals handle all keys while visible.
	if t.hasModalPage() {
		return event
	}

	// While the filter input is focused, let all keys through for typing.
	if t.GetFocus() == t.filter {
		return event
	}

	switch event.Key() {
	case tcell.KeyTab:
		t.focusNextPane()
		return nil
	case tcell.KeyBacktab:
		t.focusPreviousPane()
		return nil
	}

	switch event.Rune() {
	case 'q':
		// q quits the application.
		t.Stop()
	case '/':
		// / focuses the filter input.
		t.SetFocus(t.filter)
	case '1':
		// 1 focuses the 'Packets List' pane.
		t.SetFocus(t.packetList)
	case '2':
		// 2 focuses the 'Packets Details' pane.
		t.SetFocus(t.details)
	case '3':
		// 3 focuses the 'Packets Bytes' pane.
		t.SetFocus(t.packetBytes)
	case 'z':
		// z toggles fullscreen for the focused pane.
		t.toggleFullscreen()
	case 'L':
		// L toggles between layouts based on the focused pane.
		t.switchLayout()
	case '?':
		// ? opens the keybinds popup.
		t.showKeybindsModal()
	case 'P':
		t.ListProfiles()
	case ':':
		// : opens the command input modal.
		t.showCommandModal()
	default:
		return event
	}

	return nil
}

// focusNextPane focuses the pane after the currently focused pane. While
// fullscreen is active, the filter input is skipped because it is not a
// fullscreen pane and remains visible above the expanded pane.
func (t *TuiApp) focusNextPane() {
	switch t.GetFocus() {
	case t.packetList:
		t.SetFocus(t.details)
	case t.details:
		t.SetFocus(t.packetBytes)
	case t.packetBytes:
		t.SetFocus(t.packetList)
	}
}

// focusPreviousPane focuses the pane before the currently focused pane. While
// fullscreen is active, the filter input is skipped for the same reason as
// focusNextPane.
func (t *TuiApp) focusPreviousPane() {
	switch t.GetFocus() {
	case t.packetList:
		t.SetFocus(t.packetBytes)
	case t.details:
		t.SetFocus(t.packetList)
	case t.packetBytes:
		t.SetFocus(t.details)
	}
}
