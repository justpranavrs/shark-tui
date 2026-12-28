package app

import (
	"testing"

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

// TestAppColumnsUnknownFormat checks that an unknown standard format is rejected.
func TestAppColumnsUnknownFormat(t *testing.T) {
	t.Parallel()

	columns := newAppColumns(
		[]sharkd.ColumnInfo{{Title: "justpranavrs", Format: "%justpranavrs"}},
		nil,
	)
	if _, err := columns.frameRequestColumns(); err == nil {
		t.Fatal("frameRequestColumns() error = nil, want unknown column format error")
	}
}
