package ui

import "testing"

func TestFilterInputSetDisplayFilter(t *testing.T) {
	t.Parallel()

	filter := CreateFilterInput(nil)
	filter.SetDisplayFilter("tcp.port == 80")

	if got, want := filter.GetText(), "tcp.port == 80"; got != want {
		t.Fatalf("GetText() = %q, want %q", got, want)
	}
	if got, want := filter.DisplayFilter(), "tcp.port == 80"; got != want {
		t.Fatalf("DisplayFilter() = %q, want %q", got, want)
	}
}
