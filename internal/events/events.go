package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// InputCapture handles application-wide key presses.
func InputCapture(app *tview.Application, filter, packetList, details, packetBytes tview.Primitive) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		// While the filter input is focused, let all keys through for typing.
		switch app.GetFocus() {
		case filter:
			return event
		}

		switch event.Rune() {
		case 'q':
			// q quits the application.
			app.Stop()
		case '/':
			// / focuses the filter input.
			app.SetFocus(filter)
		case '1':
			// 1 focuses the 'Packets List' pane.
			app.SetFocus(packetList)
		case '2':
			// 2 focuses the 'Packets Details' pane.
			app.SetFocus(details)
		case '3':
			// 3 focuses the 'Packets Bytes' pane.
			app.SetFocus(packetBytes)
		default:
			return event
		}
		return nil
	}
}
