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
		// Row 0 is the header, so packet rows start at 1.
		row, _ := t.packetList.GetSelection()
		if row <= 0 {
			return event
		}
		t.showFollowerModal(row - 1)
		return nil
	default:
		return event
	}
}

// handleDetailsInputCapture handles keys pressed while the packet details pane
// is focused.
func (t *TuiApp) handleDetailsInputCapture(event *tcell.EventKey) *tcell.EventKey {
	filter := t.details.CurrentFilter()
	if filter == "" {
		return event
	}

	switch event.Rune() {
	case 'F':
		t.filter.SetDisplayFilter(filter)
		t.LoadPackets(-1)
	case 'P':
		t.showPrepareFilterModal(filter)
	default:
		return event
	}

	return nil
}

// handleInputCapture handles application-wide key presses.
func (t *TuiApp) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	// Let the error modal and prepare filter menu handle all keys while visible.
	if t.pages != nil && t.pages.HasPage(errorPage) {
		return event
	}
	if t.pages != nil && t.pages.HasPage(listModalPage) {
		return event
	}

	switch event.Key() {
	case tcell.KeyTab:
		switch t.GetFocus() {
		case t.filter:
			t.SetFocus(t.packetList)
		case t.packetList:
			t.SetFocus(t.details)
		case t.details:
			t.SetFocus(t.packetBytes)
		case t.packetBytes:
			t.SetFocus(t.filter)
		}
		return nil
	case tcell.KeyBacktab:
		switch t.GetFocus() {
		case t.filter:
			t.SetFocus(t.packetBytes)
		case t.packetList:
			t.SetFocus(t.filter)
		case t.details:
			t.SetFocus(t.packetList)
		case t.packetBytes:
			t.SetFocus(t.details)
		}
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
	default:
		return event
	}

	return nil
}
