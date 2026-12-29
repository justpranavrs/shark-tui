package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
)

// PacketList is the widget for the packet list pane, which displays all
// packets in the capture and calls onSelectChange when the selected packet
// changes.
type PacketList struct {
	*tview.Table
	content *PacketListContent

	onSelectChange func(index int)
}

// Name returns the UI name of the packet list.
func (pl *PacketList) Name() dto.UIName {
	return dto.UINamePacketList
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
		c.cells[0][column].SetText(tview.Escape(header)).SetSelectable(false).SetExpansion(1)
	}
	for row, packet := range packets {
		values := packetValues(packet.Info, len(columns))
		for column, value := range values {
			c.cells[row+1][column].SetText(tview.Escape(value))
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
func packetValues(packet sharkd.Frame, columnCount int) []string {
	values := make([]string, columnCount)
	copy(values, packet.Columns)

	return values
}

// CreatePacketList returns a new packet list pane displaying all packets in the
// capture.
func CreatePacketList(onInputCapture func(event *tcell.EventKey) *tcell.EventKey, onSelectChange func(index int)) *PacketList {
	content := &PacketListContent{}
	list := &PacketList{
		Table: tview.NewTable().
			SetBorders(false).
			SetSelectable(true, false).
			SetContent(content),
		content:        content,
		onSelectChange: onSelectChange,
	}
	list.SetBorder(true)
	list.SetTitle("Packet List")
	list.SetTitleAlign(tview.AlignLeft)
	// Keep the header row pinned at the top while the packet rows scroll.
	list.SetFixed(1, 1)
	list.SetInputCapture(onInputCapture)
	list.SetSelectionChangedFunc(func(row, _ int) {
		// Row 0 is the header, so packet rows start at 1.
		if row <= 0 || list.onSelectChange == nil {
			return
		}
		list.onSelectChange(row - 1)
	})

	// Grab the mouse event and update selection for table as a MouseScrollDown event is found
	list.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		if event == nil {
			return action, event
		}

		// Only capture mouse events which lie inside the bounding box of the table.
		x, y, w, h := list.GetInnerRect()
		mX, mY := event.Position()
		if mX < x || mX >= x+w || mY < y || mY >= y+h {
			return action, event
		}

		var key *tcell.EventKey

		// Forward the actions of mouse scrolling to the keyboard input handler.
		switch action {
		case tview.MouseScrollDown:
			key = tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
		case tview.MouseScrollUp:
			key = tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
		default:
			return action, event
		}

		if handler := list.InputHandler(); handler != nil {
			handler(key, func(tview.Primitive) {})
		}
		return tview.MouseConsumed, nil
	})

	return list
}

// Populate fills the packet list with the packets to display using the given
// column headers. It leaves the table's scroll position unchanged; callers
// starting a fresh load should call ScrollToBeginning explicitly.
func (pl *PacketList) Populate(packets []dto.Packet, columns []string) {
	pl.content.Populate(packets, columns)
}
