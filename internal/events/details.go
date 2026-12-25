package events

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// DetailsDone handles keys pressed while the packet details pane is focused.
func DetailsDone(app *tview.Application, packetList tview.Primitive, packetBytes tview.Primitive) func(key tcell.Key) {
	return func(key tcell.Key) {
		switch key {
		case tcell.KeyTab:
			// Tab moves focus to the packet bytes pane.
			app.SetFocus(packetBytes)
		case tcell.KeyBacktab:
			// Shift+Tab moves focus back to the packet list.
			app.SetFocus(packetList)
		}
	}
}
