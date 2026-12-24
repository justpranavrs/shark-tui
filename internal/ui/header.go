package ui

import (
	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/rivo/tview"
)

// CreateHeader returns a primitive which creates the header of the application.
// It consists of the name of the application with its version.
func CreateHeader() tview.Primitive {
	// title text which contains the application name and version.
	title := tview.NewTextView().
		SetText("shark-tui v" + config.SemVer).
		SetTextAlign(tview.AlignLeft)

	// Set the padding to align with the filter box border below.
	title.SetBorderPadding(0, 0, 1, 0)

	// Returns the header component by building it as a flex.
	return tview.NewFlex().SetDirection(tview.FlexColumn).AddItem(title, 0, 1, false)
}
