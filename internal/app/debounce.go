package app

import (
	"sync"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/pkg/sharkd"
	"github.com/rivo/tview"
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

// filterCompletion holds the state for debounced filter field completion.
type filterCompletion struct {
	debouncer debouncer
	// token is the filter token for the cached entries.
	token string
	// entries holds the completion entries for token.
	entries []string
}

// stop cancels any pending completion request.
func (c *filterCompletion) stop() {
	c.debouncer.stop()
}

// reset cancels any pending request and clears the cached completions.
func (c *filterCompletion) reset() {
	c.stop()
	c.token = ""
	c.entries = nil
}

// cached returns the completion entries cached for token.
func (c *filterCompletion) cached(token string) ([]string, bool) {
	if token == c.token {
		return c.entries, true
	}
	return nil, false
}

// set caches the completion entries for token.
func (c *filterCompletion) set(token string, entries []string) {
	c.token = token
	c.entries = entries
}

// hasEntries reports whether there are completion entries available.
func (c *filterCompletion) hasEntries() bool {
	return len(c.entries) > 0
}

// onFilterChanged schedules a sharkd check of the filter input text after the
// configured debounce delay.
func (t *TuiApp) onFilterChanged(text string) {
	t.filterCheck.schedule(time.Duration(t.config.UI.Filter.DebounceMs)*time.Millisecond, func() {
		_, err := t.client.Check(sharkd.CheckParams{Filter: text})
		t.QueueUpdateDraw(func() {
			if t.GetFocus() != t.filter || t.filter.GetText() != text {
				return
			}
			t.applyFilterCheckResult(err)
		})
	})
}

// onFilterAutocomplete schedules a sharkd complete request for the last token
// of the filter input text and returns any cached entries matching it.
func (t *TuiApp) onFilterAutocomplete(text string) []string {
	start, end := filterCompletionRange(text)
	token := text[start:end]
	if token == "" {
		t.filterCompletion.reset()
		return nil
	}
	if entries, ok := t.filterCompletion.cached(token); ok {
		return entries
	}

	t.filterCompletion.debouncer.schedule(time.Duration(t.config.UI.Filter.DebounceMs)*time.Millisecond, func() {
		response, err := t.client.Complete(sharkd.CompleteParams{Field: token})
		var entries []string
		if err == nil && response != nil {
			entries = completionEntries(response.Result.Field)
		}

		t.QueueUpdateDraw(func() {
			if t.GetFocus() != t.filter {
				return
			}
			currentStart, currentEnd := filterCompletionRange(t.filter.GetText())
			if t.filter.GetText()[currentStart:currentEnd] != token {
				return
			}
			t.filterCompletion.set(token, entries)
			t.filter.Autocomplete()
		})
	})

	return nil
}

// onFilterAutocompleted replaces the token being completed in the filter input
// with the selected field, preserving the rest of the filter text.
func (t *TuiApp) onFilterAutocompleted(selected string, _ int, source int) bool {
	text := t.filter.GetText()
	start, end := filterCompletionRange(text)
	if start == end {
		return true
	}

	t.filter.SetText(text[:start] + selected + text[end:])
	if source == tview.AutocompletedNavigate {
		// Keep the completion list open while navigating entries.
		t.filterCompletion.token = selected
		return false
	}
	// A token has been selected, so reset the state such that entries are cleared.
	// This allows Tabs to work properly again.
	t.filterCompletion.reset()
	return true
}

// filterCompletionRange returns the byte range of the last token in text to
// complete. Logical operators, negation, parentheses, and comparison operators
// delimit tokens and are not included. Whitespace at the end means no token is
// being typed, so an empty range at the end of text is returned.
func filterCompletionRange(text string) (start, end int) {
	end = len(text)
	if end == 0 || unicode.IsSpace(rune(text[end-1])) {
		return end, end
	}

	chunkStart := end
	for chunkStart > 0 && !unicode.IsSpace(rune(text[chunkStart-1])) {
		chunkStart--
	}

	tokenEnd := end
	for tokenEnd > chunkStart && isCompletionDelimiter(rune(text[tokenEnd-1])) {
		tokenEnd--
	}

	tokenStart := tokenEnd
	for tokenStart > chunkStart && !isCompletionDelimiter(rune(text[tokenStart-1])) {
		tokenStart--
	}
	if tokenStart == tokenEnd {
		return end, end
	}
	return tokenStart, tokenEnd
}

// isCompletionDelimiter reports whether r terminates a completion token.
func isCompletionDelimiter(r rune) bool {
	switch r {
	case '&', '|', '!', '(', ')', '=', '<', '>', '~':
		return true
	default:
		return false
	}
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
	t.filterCompletion.reset()
	t.filter.SetFieldBackgroundColor(tcell.ColorDefault)
}
