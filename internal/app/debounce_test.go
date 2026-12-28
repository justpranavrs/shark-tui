package app

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// TestDebouncerRunsOnlyLastSchedule checks that rapid schedules collapse into
// one call with the most recent function.
func TestDebouncerRunsOnlyLastSchedule(t *testing.T) {
	t.Parallel()

	var d debouncer
	var calls atomic.Int32
	var lastCall atomic.Int32

	d.schedule(10*time.Millisecond, func() {
		calls.Add(1)
		lastCall.Store(1)
	})
	d.schedule(10*time.Millisecond, func() {
		calls.Add(1)
		lastCall.Store(2)
	})
	d.schedule(10*time.Millisecond, func() {
		calls.Add(1)
		lastCall.Store(3)
	})

	time.Sleep(50 * time.Millisecond)

	if got := calls.Load(); got != 1 {
		t.Fatalf("debouncer calls = %d, want 1", got)
	}
	if got := lastCall.Load(); got != 3 {
		t.Fatalf("debouncer last call = %d, want 3", got)
	}
}

// TestDebouncerStopCancels checks that stop prevents a pending call.
func TestDebouncerStopCancels(t *testing.T) {
	t.Parallel()

	var d debouncer
	var called atomic.Bool

	d.schedule(20*time.Millisecond, func() {
		called.Store(true)
	})
	d.stop()

	time.Sleep(50 * time.Millisecond)
	if called.Load() {
		t.Fatal("debouncer call ran after stop")
	}
}

// TestFilterBackgroundValidation checks the invalid and valid background colors.
func TestFilterBackgroundValidation(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)

	tuiApp.applyFilterCheckResult(errors.New("invalid filter"))
	if _, got, _ := tuiApp.filter.GetFieldStyle().Decompose(); got != tcell.ColorRed {
		t.Fatalf("invalid filter background = %v, want red", got)
	}

	tuiApp.applyFilterCheckResult(nil)
	if _, got, _ := tuiApp.filter.GetFieldStyle().Decompose(); got != tcell.ColorGreen {
		t.Fatalf("valid filter background = %v, want green", got)
	}

	tuiApp.resetFilterBackground()
	if _, got, _ := tuiApp.filter.GetFieldStyle().Decompose(); got != tcell.ColorDefault {
		t.Fatalf("background after reset = %v, want default", got)
	}
}

// TestCompletionEntries checks that completion entries use field references.
func TestCompletionEntries(t *testing.T) {
	t.Parallel()

	fields := []sharkd.CompleteField{
		{FieldReference: "tcp.srcport", FieldType: 5, FieldName: "Source Port"},
		{FieldReference: "tcp.dstport", FieldType: 5, FieldName: "Destination Port"},
	}
	got := completionEntries(fields)
	want := []string{"tcp.srcport", "tcp.dstport"}
	if len(got) != len(want) {
		t.Fatalf("completionEntries() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("completionEntries()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestFilterAutocompleteCache checks that cached completions are returned for
// matching text and cleared for empty text.
func TestFilterAutocompleteCache(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.filterCompletionText = "tcp.src"
	tuiApp.filterCompletions = []string{"tcp.srcport"}

	got := tuiApp.onFilterAutocomplete("tcp.src")
	if len(got) != 1 || got[0] != "tcp.srcport" {
		t.Fatalf("onFilterAutocomplete() = %v, want cached completion", got)
	}

	if got := tuiApp.onFilterAutocomplete(""); got != nil {
		t.Fatalf("onFilterAutocomplete(\"\") = %v, want nil", got)
	}
	if tuiApp.filterCompletionText != "" || tuiApp.filterCompletions != nil {
		t.Fatalf("completion cache = %q, %v, want cleared", tuiApp.filterCompletionText, tuiApp.filterCompletions)
	}
}
