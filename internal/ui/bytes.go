package ui

import "github.com/rivo/tview"

// CreatePacketBytes returns a pane which shows the packet in form of its bytes.
func CreatePacketBytes() *tview.TextView {
	bytes := tview.NewTextView()
	bytes.SetBorder(true)
	bytes.SetTitle("Packet Bytes")
	bytes.SetTitleAlign(tview.AlignLeft)

	return bytes
}
