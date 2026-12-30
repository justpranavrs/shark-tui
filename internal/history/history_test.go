package history

import (
	"testing"
)

// assertItems checks and validates whether items and wantItems are similar.
func assertItems(t *testing.T, items []string, wantItems []string) {
	t.Helper()

	if len(items) != len(wantItems) {
		t.Fatalf("Items() = %v, want %v", items, wantItems)
	}
	for i, wantItem := range wantItems {
		if items[i] != wantItem {
			t.Fatalf("Items()[%d] = %q, want %q", i, items[i], wantItem)
		}
	}
}

// TestHistoryOrder checks that the history appended to the history file
// is in the correct order after reopening the History again.
// It also checks whether the history is preserved on crash.
func TestHistoryOrder(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CACHE_HOME", state)

	history, err := NewHistory(Filters)
	if err != nil {
		t.Fatalf("newTestHistory() err = %v", err)
	}

	if err := history.Extend([]string{"a", "b", "a", "c", "a"}); err != nil {
		t.Fatalf("Extend() err = %v", err)
	}

	wantItems := []string{"a", "c", "b"}
	assertItems(t, history.Items(), wantItems)

	// The application closed safely with no errors.
	if err := history.Close(); err != nil {
		t.Fatalf("Close() err = %v", err)
	}

	history, err = NewHistory(Filters)
	if err != nil {
		t.Fatalf("newTestHistory() err = %v", err)
	}
	assertItems(t, history.Items(), wantItems)

	// A crash happened and the history could not be rewritten.
	if err := history.file.Close(); err != nil {
		t.Fatalf("Close() err = %v", err)
	}

	history, err = NewHistory(Filters)
	if err != nil {
		t.Fatalf("newTestHistory() err = %v", err)
	}

	if err := history.Append("x"); err != nil {
		t.Fatalf("Append() err = %v", err)
	}
	wantItems = []string{"x", "a", "c", "b"}

	assertItems(t, history.Items(), wantItems)
}
