package ui

import "github.com/rivo/tview"

// PacketDetails is the widget for the packet details pane.
type PacketDetails struct {
	*tview.TextView
}

// CreatePacketDetails returns a new packet details pane.
func CreatePacketDetails() *PacketDetails {
	details := &PacketDetails{
		TextView: tview.NewTextView(),
	}
	details.SetBorder(true)
	details.SetTitle("Packet Details")
	details.SetTitleAlign(tview.AlignLeft)

	return details
}
