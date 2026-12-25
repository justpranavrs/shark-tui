package ui

import "github.com/rivo/tview"

// PacketBytes is the widget for the packet bytes pane.
type PacketBytes struct {
	*tview.TextView
}

// CreatePacketBytes returns a new packet bytes pane.
func CreatePacketBytes() *PacketBytes {
	bytes := &PacketBytes{
		TextView: tview.NewTextView(),
	}
	bytes.SetBorder(true)
	bytes.SetTitle("Packet Bytes")
	bytes.SetTitleAlign(tview.AlignLeft)

	return bytes
}

// Populate fills the packet bytes pane with the given bytes text.
func (pb *PacketBytes) Populate(bytes string) {
	pb.SetText(bytes)
}
