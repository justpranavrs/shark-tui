package ui

import (
	"testing"

	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// TestPacketListContentPopulate checks that content exposes the header and packet cells.
func TestPacketListContentPopulate(t *testing.T) {
	t.Parallel()

	columns := []string{"No.", "Time", "Source", "Destination", "Protocol", "Length", "Info"}
	content := &PacketListContent{}
	content.Populate([]dto.Packet{
		{Info: sharkd.Frame{Columns: []string{"1", "0.1", "10.0.0.1", "10.0.0.2", "TCP", "60", "first packet"}}},
		{Info: sharkd.Frame{Columns: []string{"2", "0.2", "10.0.0.2", "10.0.0.1", "UDP", "40"}}},
	}, columns)

	if got, want := content.GetRowCount(), 3; got != want {
		t.Fatalf("GetRowCount() = %d, want %d", got, want)
	}
	if got, want := content.GetColumnCount(), len(columns); got != want {
		t.Fatalf("GetColumnCount() = %d, want %d", got, want)
	}

	header := content.GetCell(0, 0)
	if header == nil || header.Text != columns[0] || !header.NotSelectable || header.Expansion != 1 {
		t.Fatalf("GetCell(0, 0) = %#v, want non-selectable expanding header", header)
	}
	if got, want := content.GetCell(1, 0).Text, "1"; got != want {
		t.Fatalf("GetCell(1, 0).Text = %q, want %q", got, want)
	}
	if got, want := content.GetCell(2, 6).Text, ""; got != want {
		t.Fatalf("GetCell(2, 6).Text = %q, want empty padding", got)
	}
	if cell := content.GetCell(3, 0); cell != nil {
		t.Fatalf("GetCell(3, 0) = %#v, want nil", cell)
	}
}

// TestPacketListContentPopulateReusesCells checks that Populate resizes the grid and reuses cells.
func TestPacketListContentPopulateReusesCells(t *testing.T) {
	t.Parallel()

	columns := []string{"No.", "Time", "Source", "Destination", "Protocol", "Length", "Info"}
	content := &PacketListContent{}
	content.Populate([]dto.Packet{
		{Info: sharkd.Frame{Columns: []string{"1", "0.1", "10.0.0.1", "10.0.0.2", "TCP", "60", "first packet"}}},
		{Info: sharkd.Frame{Columns: []string{"2", "0.2", "10.0.0.2", "10.0.0.1", "UDP", "40", "second packet"}}},
	}, columns)

	headerCell := content.GetCell(0, 0)
	rowCell := content.GetCell(1, 0)

	content.Populate([]dto.Packet{
		{Info: sharkd.Frame{Columns: []string{"9", "0.9", "10.0.0.3", "10.0.0.4", "ICMP", "84", "updated packet"}}},
	}, columns)

	// Cached cells means that the cell object was never replaced, but just the text inside the cell object.
	if got := content.GetCell(0, 0); got != headerCell {
		t.Fatal("Populate() replaced the header cell, want cached cell reused")
	}
	if got := content.GetCell(1, 0); got != rowCell {
		t.Fatal("Populate() replaced the packet cell, want cached cell reused")
	}
	if got, want := rowCell.Text, "9"; got != want {
		t.Fatalf("updated cell text = %q, want %q", got, want)
	}
	if got, want := content.GetRowCount(), 2; got != want {
		t.Fatalf("GetRowCount() = %d, want %d", got, want)
	}
}

// TestPacketListPopulate checks that PacketList populates its content with the given columns.
func TestPacketListPopulate(t *testing.T) {
	t.Parallel()

	list := CreatePacketList(nil, nil)
	list.Populate(
		[]dto.Packet{{Info: sharkd.Frame{Columns: []string{"1", "first"}}}},
		[]string{"No.", "Info"},
	)

	if got, want := list.content.GetRowCount(), 2; got != want {
		t.Fatalf("GetRowCount() = %d, want %d", got, want)
	}
	if got, want := list.content.GetColumnCount(), 2; got != want {
		t.Fatalf("GetColumnCount() = %d, want %d", got, want)
	}
	if got, want := list.content.GetCell(1, 1).Text, "first"; got != want {
		t.Fatalf("GetCell(1, 1).Text = %q, want %q", got, want)
	}
}
