package app

import "github.com/justpranavrs/tfin/internal/ui"

const (
	errorPage        = "error"
	listModalPage    = "list-modal"
	commandModalPage = "command-modal"
)

// showCommandModal displays the vim-style command input at the bottom of the
// page and focuses it. Clearing the input or pressing Escape closes the modal.
func (t *TuiApp) showCommandModal() {
	if t.root == nil {
		return
	}

	t.commandPreviousFocus = t.GetFocus()
	modal := ui.CreateCommandModal(
		t.handleCommandModalInputCapture,
		func(text string) {
			if text == "" {
				t.closeCommandModal()
			}
		},
		t.closeCommandModal,
	)

	t.root.AddPage(commandModalPage, modal, true, true)
}

// closeCommandModal removes the command modal and restores the previous focus.
func (t *TuiApp) closeCommandModal() {
	if t.root == nil || !t.root.HasPage(commandModalPage) {
		return
	}

	t.root.RemovePage(commandModalPage)
	previousFocus := t.commandPreviousFocus
	t.commandPreviousFocus = nil

	if previousFocus != nil {
		t.Application.SetFocus(previousFocus)
	}
}

// showListModal displays a centered list of options. Selecting an option closes
// the modal, restores the previous focus, and calls onSelect with its index.
func (t *TuiApp) showListModal(title string, options []string, onSelect func(index int)) {
	if t.root == nil {
		return
	}

	previousFocus := t.GetFocus()
	onClose := func() {
		t.root.RemovePage(listModalPage)
		t.Application.SetFocus(previousFocus)
	}

	modal := ui.CreateListModal(title, options, onSelect, onClose)
	t.root.AddPage(listModalPage, modal, true, true)
}

// showErrorModal displays err in a modal dialog over the main layout.
func (t *TuiApp) showErrorModal(err error) {
	if t.root == nil {
		return
	}

	previousFocus := t.GetFocus()
	modal := ui.CreateErrorModal(err, func() {
		t.root.RemovePage(errorPage)
		t.Application.SetFocus(previousFocus)
	})

	t.root.AddPage(errorPage, modal, true, true)
}
