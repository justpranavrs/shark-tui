package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// CommandModal is the vim-style command input shown near the bottom of a page.
type CommandModal struct {
	*tview.Grid

	input *tview.InputField
}

// CreateCommandModal returns a new command input modal centered horizontally
// with one empty row below it.
func CreateCommandModal(
	onInputCapture func(event *tcell.EventKey) *tcell.EventKey,
	onChange func(text string),
	onClose func(),
) *CommandModal {
	input := tview.NewInputField().SetLabel(":")

	input.SetBorder(true)
	input.SetTitle("Command")
	input.SetTitleAlign(tview.AlignLeft)
	input.SetFieldBackgroundColor(tcell.ColorDefault)

	input.SetInputCapture(onInputCapture)
	input.SetChangedFunc(onChange)
	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEscape {
			onClose()
		}
	})

	// The grid places the input in the middle 60% of the page and leaves one
	// empty row below it.
	grid := tview.NewGrid().
		SetColumns(-1, -8, -1).
		SetRows(0, 3, 1).
		AddItem(input, 1, 1, 1, 1, 0, 0, true)

	return &CommandModal{
		Grid:  grid,
		input: input,
	}
}

// Input returns the command input field.
func (cm *CommandModal) Input() *tview.InputField {
	return cm.input
}

// ListModal is a centered list of options displayed over the main layout.
type ListModal struct {
	*tview.Grid
}

// CreateListModal returns a centered list modal. Selecting an option calls
// onClose and then onSelect with its index; dismissing the modal calls onClose.
func CreateListModal(title string, options []string, onSelect func(index int), onClose func()) *ListModal {
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true)
	list.SetTitle(title)
	list.SetTitleAlign(tview.AlignLeft)
	for _, option := range options {
		list.AddItem(option, "", 0, nil)
	}
	list.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
		onClose()
		onSelect(index)
	})
	list.SetDoneFunc(onClose)

	grid := tview.NewGrid().
		SetColumns(0, 40, 0).
		SetRows(0, len(options)+2, 0).
		AddItem(list, 1, 1, 1, 1, 0, 0, true)

	// Capture keys at the grid level so q closes the popup regardless of
	// which list currently has focus.
	grid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune && event.Rune() == 'q' {
			onClose()
			return nil
		}
		return event
	})

	return &ListModal{Grid: grid}
}

// ErrorModal is a modal dialog displaying an error.
type ErrorModal struct {
	*tview.Modal
}

// CreateErrorModal returns a modal dialog displaying err and calling onDone
// when dismissed.
func CreateErrorModal(err error, onDone func()) *ErrorModal {
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Error: %v", err)).
		AddButtons([]string{"OK"}).
		SetBackgroundColor(tcell.ColorDefault).
		SetDoneFunc(func(int, string) {
			onDone()
		})
	// tview's Modal background setter does not update the outer Box, which
	// defaults to ContrastBackgroundColor (blue).
	modal.Box.SetBackgroundColor(tcell.ColorDefault)

	return &ErrorModal{Modal: modal}
}
