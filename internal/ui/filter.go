package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/rivo/tview"
)

// FilterInput is the widget for the filter box where packet display filters
// reside. It stores the applied display filter.
type FilterInput struct {
	*tview.InputField

	displayFilter string
}

// Name returns the UI name of the filter input.
func (fi *FilterInput) Name() dto.UIName {
	return dto.UINameFilter
}

// CreateFilterInput returns a new filter box for packet display filters.
func CreateFilterInput(onInputCapture func(event *tcell.EventKey) *tcell.EventKey) *FilterInput {
	filter := &FilterInput{
		InputField: tview.NewInputField().SetLabel(""),
	}
	filter.SetBorder(true)
	filter.SetTitle("Filter")
	filter.SetTitleAlign(tview.AlignLeft)
	filter.SetFieldBackgroundColor(tcell.ColorDefault)
	filter.SetInputCapture(onInputCapture)

	return filter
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
