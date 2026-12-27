package app

import "github.com/gdamore/tcell/v2"

// handlePacketListInputCapture handles keys pressed while the packet list pane
// is focused.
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
	case 'P':
		t.prepareDetailFilter()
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
	t.filter.SetDisplayFilter(filter)
	t.LoadPackets(-1)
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

// hasModalPage reports whether any modal page is currently open.
func (t *TuiApp) hasModalPage() bool {
	if t.pages == nil {
		return false
	}
	if t.pages.HasPage(errorPage) {
		return true
	}
	if t.pages.HasPage(listModalPage) {
		return true
	}
	return t.pages.HasPage(keybindsPage)
}

// handleInputCapture handles application-wide key presses.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let modals handle all keys while visible.
	if t.hasModalPage() {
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

	// While the filter input is focused, let all keys through for typing.
	if t.GetFocus() == t.filter {
		return event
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
	case '?':
		// ? opens the keybinds popup.
		t.showKeybindsModal()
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
	case t.filter:
		t.SetFocus(t.packetList)
	case t.packetList:
		t.SetFocus(t.details)
	case t.details:
		t.SetFocus(t.packetBytes)
	case t.packetBytes:
		if t.fullscreen {
			// Cycle back to the first packet pane instead of focusing the
			// filter input while fullscreen.
			t.SetFocus(t.packetList)
		} else {
			t.SetFocus(t.filter)
		}
	}
}

// focusPreviousPane focuses the pane before the currently focused pane. While
// fullscreen is active, the filter input is skipped for the same reason as
// focusNextPane.
func (t *TuiApp) focusPreviousPane() {
	switch t.GetFocus() {
	case t.filter:
		t.SetFocus(t.packetBytes)
	case t.packetList:
		if t.fullscreen {
			// Cycle back to the last packet pane instead of focusing the
			// filter input while fullscreen.
			t.SetFocus(t.packetBytes)
		} else {
			t.SetFocus(t.filter)
		}
	case t.details:
		t.SetFocus(t.packetList)
	case t.packetBytes:
		t.SetFocus(t.details)
	}
}
