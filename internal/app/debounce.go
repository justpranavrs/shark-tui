package app

import (
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/config"
	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// debouncer runs a function only after no new schedule occurs for a delay.
type debouncer struct {
	mu    sync.Mutex
	timer *time.Timer
	seq   uint64
}

// schedule replaces any pending call and runs fn after delay.
func (d *debouncer) schedule(delay time.Duration, fn func()) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.seq++
	seq := d.seq
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(delay, func() {
		d.mu.Lock()
		if d.seq != seq {
			d.mu.Unlock()
			return
		}
		d.mu.Unlock()
		fn()
	})
}

// stop cancels any pending call.
func (d *debouncer) stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.seq++
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}

// onFilterChanged schedules a sharkd check of the filter input text after the
// configured debounce delay.
func (t *TuiApp) onFilterChanged(text string) {
	t.filterCheck.schedule(time.Duration(config.FilterDebounceMs)*time.Millisecond, func() {
		_, err := t.client.Check(sharkd.CheckParams{Filter: text})
		t.QueueUpdateDraw(func() {
			if t.GetFocus() != t.filter {
				return
			}
			t.applyFilterCheckResult(err)
		})
	})
}

// onFilterAutocomplete schedules a sharkd complete request for the filter input
// text and returns any cached entries matching it.
func (t *TuiApp) onFilterAutocomplete(text string) []string {
	if text == "" {
		t.filterComplete.stop()
		t.filterCompletionText = ""
		t.filterCompletions = nil
		return nil
	}
	if text == t.filterCompletionText {
		return t.filterCompletions
	}

	t.filterComplete.schedule(time.Duration(config.FilterDebounceMs)*time.Millisecond, func() {
		response, err := t.client.Complete(sharkd.CompleteParams{Field: text})
		var entries []string
		if err == nil && response != nil {
			entries = completionEntries(response.Result.Field)
		}

		t.QueueUpdateDraw(func() {
			if t.GetFocus() != t.filter || t.filter.GetText() != text {
				return
			}
			t.filterCompletionText = text
			t.filterCompletions = entries
			t.filter.Autocomplete()
		})
	})

	return nil
}

// completionEntries converts completed fields into filter autocomplete entries.
func completionEntries(fields []sharkd.CompleteField) []string {
	entries := make([]string, len(fields))
	for i, field := range fields {
		entries[i] = field.FieldReference
	}
	return entries
}

// applyFilterCheckResult colors the filter input according to whether the check succeeded.
func (t *TuiApp) applyFilterCheckResult(err error) {
	if err != nil {
		t.filter.SetFieldBackgroundColor(tcell.ColorRed)
		return
	}
	t.filter.SetFieldBackgroundColor(tcell.ColorGreen)
}

// resetFilterBackground clears any validation background from the filter input
// and cancels a pending check.
func (t *TuiApp) resetFilterBackground() {
	t.filterCheck.stop()
	t.filterComplete.stop()
	t.filterCompletionText = ""
	t.filterCompletions = nil
	t.filter.SetFieldBackgroundColor(tcell.ColorDefault)
}
