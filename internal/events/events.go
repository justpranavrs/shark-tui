package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// InputCapture handles application-wide key presses.
func InputCapture(app *tview.Application, filter tview.Primitive) func(event *tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		// While the filter input is focused, let all keys through for typing.
		switch app.GetFocus() {
		case filter:
			return event
		}

		switch event.Rune() {
		case 'q':
			// q quits the application.
			return QuitKey(app)
		case '/':
			// / focuses the filter input.
			return FocusFilterKey(app, filter)
		default:
			return event
		}
	}
}

// QuitKey stops the application.
func QuitKey(app *tview.Application) *tcell.EventKey {
	app.Stop()
	return nil
}
