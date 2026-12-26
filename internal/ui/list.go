package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/shark-tui/internal/dto"
	"github.com/rivo/tview"
)

// PacketList is the widget for the packet list pane, which displays all
// packets in the capture, calls onSelectChange when the selected packet
// changes, and calls onEnter when Enter is pressed.
type PacketList struct {
	*tview.Table

	onSelectChange func(index int)
	onEnter        func()
}

// CreatePacketList returns a new packet list pane displaying all packets in the
// capture.
func CreatePacketList(onEnter func(), onSelectChange func(index int)) *PacketList {
	list := &PacketList{
		Table:          tview.NewTable().SetBorders(false).SetSelectable(true, false),
		onSelectChange: onSelectChange,
		onEnter:        onEnter,
	}
	list.SetBorder(true)
	list.SetTitle("Packet List")
	list.SetTitleAlign(tview.AlignLeft)
	// Keep the header row pinned at the top while the packet rows scroll.
	list.SetFixed(1, 1)
	list.SetInputCapture(list.handleInputCapture)
	list.SetSelectionChangedFunc(func(row, _ int) {
		// Row 0 is the header, so packet rows start at 1.
		if row <= 0 || list.onSelectChange == nil {
			return
		}
		list.onSelectChange(row - 1)
	})

	return list
}

// handleInputCapture handles keys pressed while the packet list is focused.
func (pl *PacketList) handleInputCapture(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyEnter:
		if pl.onEnter != nil {
			pl.onEnter()
		}
		return nil
	default:
		return event
	}
}

// Populate fills the packet list with the packets to display using the given
// column headers.
func (pl *PacketList) Populate(packets []dto.Packet, columns []string) {
	pl.Clear() // clear the packet list before populating
	for column, header := range columns {
		pl.SetCell(0, column, tview.NewTableCell(header).SetSelectable(false).SetExpansion(1))
	}

	for index, packet := range packets {
		values := []string{
			packet.Info.Number,
			packet.Info.Time,
			packet.Info.Source,
			packet.Info.Destination,
			packet.Info.Protocol,
			packet.Info.Length,
			packet.Info.Info,
		}

		for column, value := range values {
			pl.SetCell(index+1, column, tview.NewTableCell(value))
		}
	}

	// The table starts in track-end mode while empty, which would hide the
	// header row once packets are added. Scroll back to the first row.
	pl.ScrollToBeginning()
}
