package ui

import "testing"

// TestCreateCommandModal checks the command input label and that text changes
// are forwarded to the onChange callback.
func TestCreateCommandModal(t *testing.T) {
	t.Parallel()

	var changed string
	modal := CreateCommandModal(nil, func(text string) {
		changed = text
	}, nil)
	if got, want := modal.Input().GetLabel(), ":"; got != want {
		t.Fatalf("Input().GetLabel() = %q, want %q", got, want)
	}

	modal.Input().SetText("wqa")
	if got, want := modal.Input().GetText(), "wqa"; got != want {
		t.Fatalf("Input().GetText() = %q, want %q", got, want)
	}
	if got, want := changed, "wqa"; got != want {
		t.Fatalf("onChange text = %q, want %q", got, want)
	}
}
