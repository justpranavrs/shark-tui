package ui

import "github.com/rivo/tview"

// CreatePacketDetails returns a pane which contains the packet details in a with a view in a Protocol Tree.
// It shows details of each field inside a protocol.
func CreatePacketDetails() *tview.TextView {
	details := tview.NewTextView()
	details.SetBorder(true)
	details.SetTitle("Packet Details")
	details.SetTitleAlign(tview.AlignLeft)

	return details
}
