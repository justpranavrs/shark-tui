package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// BytesDone handles keys pressed while the packet bytes pane is focused.
func BytesDone(app *tview.Application, details tview.Primitive, filter tview.Primitive) func(key tcell.Key) {
	return func(key tcell.Key) {
		switch key {
		case tcell.KeyTab:
			// Tab moves focus back to the filter input.
			app.SetFocus(filter)
		case tcell.KeyBacktab:
			// Shift+Tab moves focus back to the packet details pane.
			app.SetFocus(details)
		}
	}
}
