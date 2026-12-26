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
	content *PacketListContent

	onSelectChange func(index int)
	onEnter        func()
}

// PacketListContent implements tview.TableContent for the packet list table.
type PacketListContent struct {
	tview.TableContentReadOnly

	columns []string
	cells   [][]*tview.TableCell
}

// GetCell returns the cached cell at the given row and column.
func (c *PacketListContent) GetCell(row, column int) *tview.TableCell {
	if row < 0 || row >= len(c.cells) || column < 0 || column >= len(c.columns) {
		return nil
	}
	if column >= len(c.cells[row]) {
		return nil
	}

	return c.cells[row][column]
}

// GetRowCount returns the number of rows, including the header row.
func (c *PacketListContent) GetRowCount() int {
	return len(c.cells)
}

// GetColumnCount returns the number of columns.
func (c *PacketListContent) GetColumnCount() int {
	return len(c.columns)
}

// Populate updates the header and packet rows, resizing the cached cells and
// reusing them when possible.
func (c *PacketListContent) Populate(packets []dto.Packet, columns []string) {
	c.columns = columns
	c.resize(len(packets)+1, len(columns))

	for column, header := range columns {
		c.cells[0][column].SetText(header).SetSelectable(false).SetExpansion(1)
	}
	for row, packet := range packets {
		values := packetValues(packet.Info, len(columns))
		for column, value := range values {
			c.cells[row+1][column].SetText(value)
		}
	}
}

// resize grows or shrinks the cached cell grid to the requested dimensions.
func (c *PacketListContent) resize(rowCount, columnCount int) {
	if len(c.cells) > rowCount {
		c.cells = c.cells[:rowCount]
	}
	for len(c.cells) < rowCount {
		c.cells = append(c.cells, nil)
	}
	for row := range c.cells {
		if len(c.cells[row]) > columnCount {
			c.cells[row] = c.cells[row][:columnCount]
		}
		for len(c.cells[row]) < columnCount {
			c.cells[row] = append(c.cells[row], tview.NewTableCell(""))
		}
	}
}

// packetValues returns the packet list values for a packet, padded with empty
// strings to fill the given number of columns.
func packetValues(packet dto.PacketInfo, columnCount int) []string {
	values := make([]string, columnCount)
	copy(values, packet)

	return values
}

// CreatePacketList returns a new packet list pane displaying all packets in the
// capture.
func CreatePacketList(onEnter func(), onSelectChange func(index int)) *PacketList {
	content := &PacketListContent{}
	list := &PacketList{
		Table: tview.NewTable().
			SetBorders(false).
			SetSelectable(true, false).
			SetContent(content),
		content:        content,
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
	pl.content.Populate(packets, columns)

	// The table starts in track-end mode while empty, which would hide the
	// header row once packets are added. Scroll back to the first row.
	pl.ScrollToBeginning()
}
