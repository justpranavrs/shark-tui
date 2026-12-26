package ui

import (
	"slices"
	"strings"
	"testing"
)

func TestFormatBytes(t *testing.T) {
	t.Parallel()

	data := []byte{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
		0x10, 0x11, 0x12,
	}

	want := "" +
		"0000  " +
		`["0"]00[""] ["1"]01[""] ["2"]02[""] ["3"]03[""] ` +
		`["4"]04[""] ["5"]05[""] ["6"]06[""] ["7"]07[""] ` +
		`["8"]08[""] ["9"]09[""] ["10"]0a[""] ["11"]0b[""] ` +
		`["12"]0c[""] ["13"]0d[""] ["14"]0e[""] ["15"]0f[""] ` +
		"  " +
		`["0"].[""]["1"].[""]["2"].[""]["3"].[""]` +
		`["4"].[""]["5"].[""]["6"].[""]["7"].[""]` +
		`["8"].[""]["9"].[""]["10"].[""]["11"].[""]` +
		`["12"].[""]["13"].[""]["14"].[""]["15"].[""]` +
		"\n" +
		"0010  " +
		`["16"]10[""] ["17"]11[""] ["18"]12[""] ` +
		strings.Repeat(" ", 39) + // 13 empty hex cells
		"  " +
		`["16"].[""]["17"].[""]["18"].[""]` +
		"\n"

	if got := formatBytes(data); got != want {
		t.Fatalf("formatBytes() = %q, want %q", got, want)
	}
}

func TestFormatBytesPrintableASCII(t *testing.T) {
	t.Parallel()

	data := []byte("Hi \x00\x7f~")

	want := "" +
		"0000  " +
		`["0"]48[""] ["1"]69[""] ["2"]20[""] ` +
		`["3"]00[""] ["4"]7f[""] ["5"]7e[""] ` +
		strings.Repeat(" ", 30) + // 10 empty hex cells
		"  " +
		`["0"]H[""]["1"]i[""]["2"] [""]` +
		`["3"].[""]["4"].[""]["5"]~[""]` +
		"\n"

	if got := formatBytes(data); got != want {
		t.Fatalf("formatBytes() = %q, want %q", got, want)
	}
}

func TestPacketBytesHighlight(t *testing.T) {
	t.Parallel()

	pb := CreatePacketBytes()
	pb.Populate([]byte{0x00, 0x01, 0x02, 0x03})
	pb.Highlight([]int{1, 2})

	got := pb.textView.GetHighlights()
	slices.Sort(got)
	if !slices.Equal(got, []string{"1", "2"}) {
		t.Fatalf("GetHighlights() = %v, want [1 2]", got)
	}

	pb.Highlight(nil)
	if got := pb.textView.GetHighlights(); len(got) != 0 {
		t.Fatalf("GetHighlights() after clear = %v, want empty", got)
	}
}
