package dto

import "github.com/rivo/tview"

// Arrangement specifies how the packet panes are placed on the screen.
type Arrangement int

const (
	// ArrangementStacked structures the panes in a vertical direction.
	ArrangementStacked Arrangement = iota

	// ArrangementColumns structures the panes in a horizontal direction.
	ArrangementColumns

	// ArrangementMainTop keeps the main pane on top in full width, with the
	// other panes side by side below it.
	ArrangementMainTop

	// ArrangementMainBottom keeps the main pane at the bottom in full width,
	// with the other panes side by side above it.
	ArrangementMainBottom

	// ArrangementMainLeft keeps the main pane on the left in half width, with
	// the other panes stacked on the right.
	ArrangementMainLeft

	// ArrangementMainRight keeps the main pane on the right in half width, with
	// the other panes stacked on the left.
	ArrangementMainRight
)

// Layout describes how the packet panes are placed on the screen.
type Layout struct {
	// Arrangement is the placement of the panes.
	Arrangement Arrangement

	// Main is the pane given its own half of the screen. It is ignored by the
	// stacked and columns arrangements.
	Main tview.Primitive

	// Fullscreen reports whether the focused pane fills the root layout.
	// Fullscreen takes precedence over Arrangement and Main.
	Fullscreen bool
}

func ListArrangements() []Arrangement {
	return []Arrangement{
		ArrangementStacked,
		ArrangementColumns,
		ArrangementMainTop,
		ArrangementMainBottom,
		ArrangementMainLeft,
		ArrangementMainRight,
	}
}
