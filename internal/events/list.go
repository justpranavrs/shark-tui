package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ListInputCapture handles keys pressed while the packet list is focused.
func ListInputCapture(app *tview.Application, filter tview.Primitive, details tview.Primitive) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			// Tab moves focus to the packet details pane.
			app.SetFocus(details)
			return nil
		case tcell.KeyBacktab:
			// Shift+Tab moves focus back to the filter input.
			app.SetFocus(filter)
			return nil
		case tcell.KeyEnter:
			// Enter moves focus to the packet details pane.
			app.SetFocus(details)
			return nil
		default:
			return event
		}
	}
}
