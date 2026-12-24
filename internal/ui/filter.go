package ui

import "github.com/rivo/tview"

// CreateFilterBox returns a pane which creates the filter box where packet display filters reside.
func CreateFilterBox() *tview.InputField {
	input := tview.NewInputField().SetLabel("")
	input.SetBorder(true)
	input.SetTitle("Filter")
	input.SetTitleAlign(tview.AlignLeft)

	return input
}
