package app

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	errorPage     = "error"
	listModalPage = "list-modal"
)

// showListModal displays a centered list of options. Selecting an option closes
// the modal, restores the previous focus, and calls onSelect with its index.
func (t *TuiApp) showListModal(title string, options []string, onSelect func(index int)) {
	previousFocus := t.GetFocus()
	onClose := func() {
		t.root.RemovePage(listModalPage)
		t.Application.SetFocus(previousFocus)
	}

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

	t.root.AddPage(listModalPage, grid, true, true)
}

// showErrorModal displays err in a modal dialog over the main layout.
func (t *TuiApp) showErrorModal(err error) {
	previousFocus := t.GetFocus()
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Error: %v", err)).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(int, string) {
			t.root.RemovePage(errorPage)
			t.Application.SetFocus(previousFocus)
		})

	t.root.AddPage(errorPage, modal, true, true)
}
