package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ListInputCapture handles keys pressed while the packet list is focused.
func ListInputCapture(app *tview.Application, filter, details tview.Primitive) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			// Tab moves focus to the packet details pane.
			app.SetFocus(details)
		case tcell.KeyBacktab:
			// Shift+Tab moves focus back to the filter input.
			app.SetFocus(filter)
		case tcell.KeyEnter:
			// Enter moves focus to the packet details pane.
			app.SetFocus(details)
		default:
			return event
		}
		return nil
	}
}
