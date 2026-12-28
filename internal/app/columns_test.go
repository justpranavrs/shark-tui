package app

import (
	"testing"

	"github.com/justpranavrs/tfin/internal/config"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// TestAppColumns checks that column titles and frames columns are produced in
// the same order, with standard and custom formats converted correctly.
func TestAppColumns(t *testing.T) {
	t.Parallel()

	columns := newAppColumns(
		[]sharkd.ColumnInfo{
			{Title: "No.", Format: "%m", Visible: true},
			{Title: "Source", Format: "%s", Visible: true},
			{Title: "Address", Format: "%Cus:ip.addr:0", Visible: true},
		},
		[]sharkd.InfoColumn{
			{Name: "Absolute time", Format: "%At"},
			{Name: "Source address", Format: "%s"},
			{Name: "Number", Format: "%m"},
		},
		nil,
	)

	titles := columns.titles()
	wantTitles := []string{"No.", "Source", "Address"}
	if len(titles) != len(wantTitles) {
		t.Fatalf("titles() = %v, want %v", titles, wantTitles)
	}
	for i := range wantTitles {
		if titles[i] != wantTitles[i] {
			t.Fatalf("titles()[%d] = %q, want %q", i, titles[i], wantTitles[i])
		}
	}

	frameColumns, err := columns.frameRequestColumns()
	if err != nil {
		t.Fatalf("frameRequestColumns() error = %v", err)
	}
	wantFrameColumns := []sharkd.FrameColumn{
		{Format: 2},
		{Format: 1},
		{Custom: "ip.addr:0"},
	}
	if len(frameColumns) != len(wantFrameColumns) {
		t.Fatalf("frameRequestColumns() = %#v, want %#v", frameColumns, wantFrameColumns)
	}
	for i := range wantFrameColumns {
		if frameColumns[i] != wantFrameColumns[i] {
			t.Fatalf("frameRequestColumns()[%d] = %#v, want %#v", i, frameColumns[i], wantFrameColumns[i])
		}
	}
}

// TestAppColumnsToggleCustomColumn checks that adding or removing a custom
// column using the field name as both its title and format expression.
func TestAppColumnsToggleCustomColumn(t *testing.T) {
	t.Parallel()

	columns := newAppColumns(nil, nil, nil)
	if err := columns.toggleCustomColumn("tcp.srcport"); err != nil {
		t.Fatalf("addCustomColumn() = %v", err)
	}

	titles := columns.titles()
	if len(titles) != 1 || titles[0] != "(tcp.srcport)" {
		t.Fatalf("titles() = %v, want [(tcp.srcport)]", titles)
	}

	frameColumns, err := columns.frameRequestColumns()
	if err != nil {
		t.Fatalf("frameRequestColumns() error = %v", err)
	}
	want := []sharkd.FrameColumn{{Custom: "tcp.srcport:0"}}
	if len(frameColumns) != len(want) || frameColumns[0] != want[0] {
		t.Fatalf("frameRequestColumns() = %#v, want %#v", frameColumns, want)
	}

	if err := columns.toggleCustomColumn("tcp.srcport"); err != nil {
		t.Fatalf("addCustomColumn() = %v", err)
	}

	titles = columns.titles()
	if len(titles) != 0 {
		t.Fatalf("titles() = %v, want [(tcp.srcport)]", titles)
	}
}

// TestAppColumnsUnknownFormat checks that an unknown standard format is rejected.
func TestAppColumnsUnknownFormat(t *testing.T) {
	t.Parallel()

	columns := newAppColumns(
		[]sharkd.ColumnInfo{{Title: "justpranavrs", Format: "%justpranavrs", Visible: true}},
		nil,
		nil,
	)
	if _, err := columns.frameRequestColumns(); err == nil {
		t.Fatal("frameRequestColumns() error = nil, want unknown column format error")
	}
}

// TestAppColumnsWithCustomColumn checks that creating appColumns with default columns
// builds the array of sharkd.ColumnInfo correctly.
func TestAppColumnsWithCustomColumn(t *testing.T) {
	t.Parallel()

	columns := newAppColumns(nil, nil, []config.Column{
		{
			Title:     "Source Port",
			FieldName: "tcp.srcport",
		},
		{
			Title:     "Destination Port",
			FieldName: "tcp.dstport",
		},
	})

	titles := columns.titles()
	if len(titles) != 2 || titles[0] != "Source Port" {
		t.Fatalf("titles() = %v, want [Source Port]", titles)
	}

	frameColumns, err := columns.frameRequestColumns()
	if err != nil {
		t.Fatalf("frameRequestColumns() error = %v", err)
	}
	want := []sharkd.FrameColumn{{Custom: "tcp.srcport:0"}, {Custom: "tcp.dstport:0"}}
	if len(frameColumns) != len(want) || frameColumns[0] != want[0] {
		t.Fatalf("frameRequestColumns() = %#v, want %#v", frameColumns, want)
	}
}
