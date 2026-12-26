package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rivo/tview"
)

// PacketBytes is the widget for the packet bytes pane.
type PacketBytes struct {
	*tview.Frame
	textView *tview.TextView
}

// CreatePacketBytes returns a new packet bytes pane.
func CreatePacketBytes() *PacketBytes {
	textView := tview.NewTextView()
	textView.SetRegions(true)
	textView.SetToggleHighlights(false)
	frame := tview.NewFrame(textView)
	frame.SetBorders(0, 1, 0, 0, 1, 1)
	frame.SetBorder(true)
	frame.SetTitle("Packet Bytes")
	frame.SetTitleAlign(tview.AlignLeft)

	return &PacketBytes{
		Frame:    frame,
		textView: textView,
	}
}

// Focus keeps focus on the frame wrapper so Application.GetFocus returns the
// PacketBytes widget instead of the wrapped TextView.
func (pb *PacketBytes) Focus(delegate func(p tview.Primitive)) {
	pb.Box.Focus(delegate)
}

// HasFocus reports whether the frame wrapper itself has focus.
func (pb *PacketBytes) HasFocus() bool {
	return pb.Box.HasFocus()
}

// Populate fills the packet bytes pane with the given raw bytes.
func (pb *PacketBytes) Populate(data []byte) {
	pb.textView.SetText(formatBytes(data))
	pb.textView.Highlight()
}

// Clear removes all bytes and clears any existing highlight.
func (pb *PacketBytes) Clear() {
	pb.textView.Clear()
	pb.textView.Highlight()
}

// Highlight highlights the bytes in the given [start, length] range and scrolls
// them into view. A nil or empty range clears any existing highlight.
func (pb *PacketBytes) Highlight(span []int) {
	if len(span) < 2 || span[0] < 0 || span[1] <= 0 {
		pb.textView.Highlight()
		return
	}

	start, length := span[0], span[1]
	regionIDs := make([]string, 0, length)
	for i := start; i < start+length; i++ {
		regionIDs = append(regionIDs, strconv.Itoa(i))
	}

	pb.textView.Highlight(regionIDs...)
	pb.textView.ScrollToHighlight()
}

// formatBytes formats raw bytes as rows of up to 16 space-separated hex bytes
// followed by their printable ASCII characters, each prefixed by a four-digit
// hex offset and wrapped in a numbered region.
func formatBytes(data []byte) string {
	if len(data) == 0 {
		return ""
	}

	var builder strings.Builder
	for offset := 0; offset < len(data); offset += 16 {
		row := data[offset:min(offset+16, len(data))]
		fmt.Fprintf(&builder, "%04x  ", offset)
		for i, value := range row {
			fmt.Fprintf(&builder, "[\"%d\"]%02x[\"\"] ", offset+i, value)
		}
		for range 16 - len(row) {
			builder.WriteString("   ")
		}
		builder.WriteString("  ")
		for i, value := range row {
			fmt.Fprintf(&builder, "[\"%d\"]%c[\"\"]", offset+i, printableASCII(value))
		}
		builder.WriteByte('\n')
	}

	return builder.String()
}

// printableASCII returns value if it is printable ASCII, otherwise a dot.
func printableASCII(value byte) byte {
	if value >= 0x20 && value <= 0x7e {
		return value
	}

	return '.'
}
