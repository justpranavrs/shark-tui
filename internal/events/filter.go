package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// FocusFilterKey handles the "/" key by focusing the filter input.
func FocusFilterKey(app *tview.Application, filter tview.Primitive) *tcell.EventKey {
	app.SetFocus(filter)
	return nil
}

// FilterDone handles keys pressed while the filter input is focused.
func FilterDone(app *tview.Application, packetList tview.Primitive, packetBytes tview.Primitive, applyFilter func()) func(key tcell.Key) {
	return func(key tcell.Key) {
		switch key {
		case tcell.KeyTab:
			// Tab moves focus to the packet list.
			app.SetFocus(packetList)
		case tcell.KeyBacktab:
			// Shift+Tab moves focus back to the packet bytes pane.
			app.SetFocus(packetBytes)
		case tcell.KeyEnter:
			// Enter applies the filter, then moves focus to the packet list.
			applyFilter()
			app.SetFocus(packetList)
		}
	}
}
