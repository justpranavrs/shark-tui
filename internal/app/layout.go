package app

import (
	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/rivo/tview"
)

// toggleFullscreen toggles whether the focused pane fills the root layout.
func (t *TuiApp) toggleFullscreen() {
	if t.layout.Fullscreen {
		newLayout := t.layout
		newLayout.Fullscreen = false
		t.setLayout(newLayout)
	} else {
		t.applyFullscreenLayout(t.GetFocus())
		t.layout.Fullscreen = true
	}
}

// switchLayout moves to the next arrangement, making the focused pane the
// main pane.
func (t *TuiApp) switchLayout() {
	// The focused pane becomes the main pane of the next layout.
	focus := t.GetFocus()

	// arrangements lists the layouts in the order they are cycled through.
	arrangements := dto.ListArrangements()

	// Wrap around to the first arrangement after the last one.
	nextArrangement := arrangements[0]
	for i, arrangement := range arrangements {
		if arrangement == t.layout.Arrangement {
			nextArrangement = arrangements[(i+1)%len(arrangements)]
			break
		}
	}
	newLayout := dto.Layout{
		Arrangement: nextArrangement,
		Main:        focus,
		Fullscreen:  t.layout.Fullscreen,
	}
	t.setLayout(newLayout)
}

// reloadLayout rebuilds the panes from the current configuration's layout.
func (t *TuiApp) reloadLayout() {
	t.layout = dto.Layout{
		Arrangement: t.config.UI.Layout.Arrangement,
		Main:        t.paneFromName(t.config.UI.Layout.Main),
		Fullscreen:  t.layout.Fullscreen,
	}
	t.setLayout(t.layout)
}

// paneFromName returns the packet pane matching name, defaulting to the packet
// list for unknown names.
func (t *TuiApp) paneFromName(name dto.UIName) tview.Primitive {
	switch name {
	case dto.UINamePacketDetails:
		return t.details
	case dto.UINamePacketBytes:
		return t.packetBytes
	case dto.UINamePacketList:
		return t.packetList
	default:
		return t.packetList
	}
}

// setLayout rebuilds the body with the panes placed according to layout. The
// filter input is outside the body and is not affected.
func (t *TuiApp) setLayout(layout dto.Layout) {
	// Remember the layout so the next switch continues from it.
	t.layout = layout

	// A fullscreen layout will return immediately because it does not care about arrangement and main.
	if layout.Fullscreen {
		t.applyFullscreenLayout(layout.Main)
		return
	}

	// Remove the panes of the previous layout before adding them again.
	t.body.Clear()

	focus := t.GetFocus()
	arrangement := layout.Arrangement
	main := layout.Main

	layoutConfig := t.config.UI.Layout
	panes := []tview.Primitive{t.packetList, t.details, t.packetBytes}

	switch arrangement {
	// Stacked and columns place all three panes in one direction.
	case dto.ArrangementStacked, dto.ArrangementColumns:
		direction := tview.FlexRow
		if arrangement == dto.ArrangementColumns {
			direction = tview.FlexColumn
		}
		t.body = t.body.SetDirection(direction)

		if layoutConfig.ExpandFocusedSidePanel {
			// Give the main pane more space than the other two.
			for _, pane := range panes {
				if pane == focus {
					t.body.AddItem(pane, 0, layoutConfig.ExpandSidePanelWeight, false)
				} else {
					t.body.AddItem(pane, 0, 1, false)
				}
			}
		} else {
			// Keep the configured proportions and only restore the focus.
			t.body = t.body.AddItem(t.packetList, 0, layoutConfig.PacketListProportion, false).
				AddItem(t.details, 0, layoutConfig.PacketDetailsProportion, false).
				AddItem(t.packetBytes, 0, layoutConfig.PacketBytesProportion, false)
		}
		// Setting it with application avoids the initial check in t.SetFocus
		t.Application.SetFocus(focus)

	// Main top and bottom give the main pane one row, with the other two side
	// by side in the other row.
	case dto.ArrangementMainTop, dto.ArrangementMainBottom:
		t.body = t.body.SetDirection(tview.FlexRow)

		if arrangement == dto.ArrangementMainTop {
			t.body = t.body.AddItem(main, 0, 1, true)
		}

		// panels holds the two panes that are not the main pane.
		panels := tview.NewFlex().SetDirection(tview.FlexColumn)
		for _, pane := range panes {
			if pane == main {
				continue
			}

			if layoutConfig.ExpandFocusedSidePanel && pane == focus {
				panels.AddItem(pane, 0, layoutConfig.ExpandSidePanelWeight, false)
			} else {
				panels.AddItem(pane, 0, 1, false)
			}
		}

		t.body = t.body.AddItem(panels, 0, 1, false)

		if arrangement == dto.ArrangementMainBottom {
			t.body = t.body.AddItem(main, 0, 1, true)
		}

	// Main left and right give the main pane one column, with the other two
	// stacked in the other column.
	case dto.ArrangementMainLeft, dto.ArrangementMainRight:
		t.body = t.body.SetDirection(tview.FlexColumn)

		if arrangement == dto.ArrangementMainLeft {
			t.body = t.body.AddItem(main, 0, 1, true)
		}

		// panels holds the two panes that are not the main pane.
		panels := tview.NewFlex().SetDirection(tview.FlexRow)
		for _, pane := range panes {
			if pane == main {
				continue
			}

			if layoutConfig.ExpandFocusedSidePanel && pane == focus {
				panels.AddItem(pane, 0, layoutConfig.ExpandSidePanelWeight, false)
			} else {
				panels.AddItem(pane, 0, 1, false)
			}
		}

		t.body = t.body.AddItem(panels, 0, 1, false)

		if arrangement == dto.ArrangementMainRight {
			t.body = t.body.AddItem(main, 0, 1, true)
		}
	}
}

// applyNormalLayout expands next and shrinks previous within the flex that
// holds them. Panes outside that flex are ignored by ResizeItem.
func (t *TuiApp) applyNormalLayout(nextFocus, previousFocus tview.Primitive) {
	if nextFocus == previousFocus {
		return
	}

	layoutConfig := t.config.UI.Layout

	if t.body == nil || !layoutConfig.ExpandFocusedSidePanel {
		return
	}

	// Assume arrangements as either ArrangementStacked or ArrangementColumns.
	target, ok := t.body, true

	// Get the sidePanels based on arrangements.
	switch t.layout.Arrangement {
	case dto.ArrangementMainTop, dto.ArrangementMainLeft:
		target, ok = t.body.GetItem(1).(*tview.Flex)
	case dto.ArrangementMainBottom, dto.ArrangementMainRight:
		target, ok = t.body.GetItem(0).(*tview.Flex)
	}
	if !ok {
		return
	}

	// Resize only on the sidePanels.
	// If layout.Main was passed as nextFocus or previousFocus, it will be ignored.
	target.ResizeItem(nextFocus, 0, layoutConfig.ExpandSidePanelWeight)
	target.ResizeItem(previousFocus, 0, 1)
}

// applyFullscreenLayout expands the given pane and collapses the other packet
// panes. The filter input is deliberately left out of the resizing so it keeps
// its fixed height and stays visible while a packet pane is fullscreen.
func (t *TuiApp) applyFullscreenLayout(focus tview.Primitive) {
	if t.body == nil || focus == t.filter {
		return
	}

	// Clear the contents of the fullscreen and add the primitive as full screen
	t.body.Clear().AddItem(focus, 0, 1, true)
}
