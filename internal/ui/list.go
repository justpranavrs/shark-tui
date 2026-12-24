package ui

import "github.com/rivo/tview"

// CreatePacketList returns a pane which contains the list of packets from the packet capture.
// It gives a brief information on the packet.
func CreatePacketList() *tview.Table {
	table := tview.NewTable().SetBorders(true).SetSelectable(true, false)
	table.SetBorder(true)
	table.SetTitle("Packet List")
	table.SetTitleAlign(tview.AlignLeft)

	return table
}
