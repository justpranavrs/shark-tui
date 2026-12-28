package app

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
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

// TestFilterCompletionRange checks that only the last filter token is selected
// for completion and operators and parentheses are excluded.
func TestFilterCompletionRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "empty", text: "", want: ""},
		{name: "single field", text: "tcp.src", want: "tcp.src"},
		{name: "and expression", text: "ip.addr == 10.0.0.1 && tcp.src", want: "tcp.src"},
		{name: "or expression", text: "tcp.src || udp.port", want: "udp.port"},
		{name: "negated parentheses", text: "tcp && !(ip.addr", want: "ip.addr"},
		{name: "closed parentheses", text: "!(tcp.src)", want: "tcp.src"},
		{name: "without spaces", text: "tcp.port==80&&ip.addr", want: "ip.addr"},
		{name: "comparison operator", text: "tcp.port!=80", want: "80"},
		{name: "trailing whitespace", text: "tcp.src ", want: ""},
		{name: "trailing operator", text: "tcp.src &&", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			start, end := filterCompletionRange(tt.text)
			if got := tt.text[start:end]; got != tt.want {
				t.Fatalf("filterCompletionRange(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

// TestFilterAutocompleteCache checks that cached completions are returned for
// a matching last token, even with a different filter prefix, and cleared when
// no token is being typed.
func TestFilterAutocompleteCache(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.filterCompletionToken = "tcp.src"
	tuiApp.filterCompletions = []string{"tcp.srcport"}

	got := tuiApp.onFilterAutocomplete("ip.addr == 10.0.0.1 && tcp.src")
	if len(got) != 1 || got[0] != "tcp.srcport" {
		t.Fatalf("onFilterAutocomplete() = %v, want cached completion", got)
	}

	if got := tuiApp.onFilterAutocomplete(""); got != nil {
		t.Fatalf("onFilterAutocomplete(\"\") = %v, want nil", got)
	}
	if tuiApp.filterCompletionToken != "" || tuiApp.filterCompletions != nil {
		t.Fatalf("completion cache = %q, %v, want cleared", tuiApp.filterCompletionToken, tuiApp.filterCompletions)
	}
}

// TestFilterAutocompletedReplacesLastToken checks that selecting a completion
// only replaces the last token and preserves the surrounding filter text.
func TestFilterAutocompletedReplacesLastToken(t *testing.T) {
	t.Parallel()

	tuiApp := newTestTuiApp(t)
	tuiApp.filter.SetText("!(ip.addr == 10.0.0.1) && !(tcp.src)")

	if open := tuiApp.onFilterAutocompleted("tcp.srcport", 0, tview.AutocompletedEnter); !open {
		t.Fatal("onFilterAutocompleted() = false, want list closed")
	}
	want := "!(ip.addr == 10.0.0.1) && !(tcp.srcport)"
	if got := tuiApp.filter.GetText(); got != want {
		t.Fatalf("filter text = %q, want %q", got, want)
	}
}
