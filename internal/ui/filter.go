package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// FilterInput is the widget for the filter box where packet display filters
// reside. It stores the applied display filter and calls onEnter when Enter is
// pressed.
type FilterInput struct {
	*tview.InputField

	displayFilter string
	onEnter       func()
}

// CreateFilterInput returns a new filter box for packet display filters.
func CreateFilterInput(onEnter func()) *FilterInput {
	filter := &FilterInput{
		InputField: tview.NewInputField().SetLabel(""),
		onEnter:    onEnter,
	}
	filter.SetBorder(true)
	filter.SetTitle("Filter")
	filter.SetTitleAlign(tview.AlignLeft)
	filter.SetDoneFunc(filter.handleDone)

	return filter
}

// handleDone handles keys which finish editing the filter input.
func (fi *FilterInput) handleDone(key tcell.Key) {
	if key != tcell.KeyEnter {
		return
	}

	fi.displayFilter = fi.GetText()
	if fi.onEnter != nil {
		fi.onEnter()
	}
}

// DisplayFilter returns the display filter applied on the last Enter press.
func (fi *FilterInput) DisplayFilter() string {
	return fi.displayFilter
}

// SetDisplayFilter sets the filter text and the applied display filter.
func (fi *FilterInput) SetDisplayFilter(filter string) {
	fi.SetText(filter)
	fi.displayFilter = filter
}
