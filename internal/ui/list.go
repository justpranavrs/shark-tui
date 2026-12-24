package ui

import (
	"github.com/justpranavrs/shark-tui/internal/tshark"
	"github.com/rivo/tview"
)

// CreatePacketList returns a pane which contains the list of packets from the packet capture.
// It gives a brief information on the packet.
func CreatePacketList() *tview.Table {
	table := tview.NewTable().SetBorders(false).SetSelectable(true, false)
	table.SetBorder(true)
	table.SetTitle("Packet List")
	table.SetTitleAlign(tview.AlignLeft)
	// Keep the header row pinned at the top while the packet rows scroll.
	table.SetFixed(1, 1)

	return table
}

// PopulatePacketList fills the packet list table with column headers and one
// row per parsed packet.
func PopulatePacketList(table *tview.Table, packets []tshark.Packet) {
	for column, header := range tshark.Headers {
		table.SetCell(0, column, tview.NewTableCell(header).SetSelectable(false).SetExpansion(1))
	}

	for index, packet := range packets {
		values := []string{
			packet.Number,
			packet.Time,
			packet.Source,
			packet.Destination,
			packet.Protocol,
			packet.Length,
			packet.Info,
		}

		for column, value := range values {
			table.SetCell(index+1, column, tview.NewTableCell(value))
		}
	}

	// The table starts in track-end mode while empty, which would hide the
	// header row once packets are added. Scroll back to the first row.
	table.ScrollToBeginning()
}
