package app

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const keybindsPage = "keybinds"

// keybind describes a shortcut shown in the keybinds popup.
type keybind struct {
	key         string
	description string
	action      func()
}

// keybindLabel returns the display text for a keybind.
func keybindLabel(binding keybind) string {
	return fmt.Sprintf("%s - %s", binding.key, binding.description)
}

// currentPaneKeybinds returns the focused pane's title and shortcuts.
func (t *TuiApp) currentPaneKeybinds() (string, []keybind) {
	switch t.GetFocus() {
	case t.filter:
		return "Filter Input", []keybind{
			{
				key:         "Tab",
				description: "return to the previous pane",
				action:      func() { t.SetFocus(t.previousPane) },
			},
			{
				key:         "Shift+Tab",
				description: "move focus to the previous pane",
				action:      func() { t.SetFocus(t.previousPane) },
			},
		}
	case t.packetList:
		return "Packet List", []keybind{
			{
				key:         "Enter",
				description: "focus the packet details pane",
				action:      func() { t.SetFocus(t.details) },
			},
			{
				key:         "S",
				description: "follow a stream from the selected packet",
				action:      t.showSelectedFollowerModal,
			},
		}
	case t.details:
		return "Packet Details", []keybind{
			{
				key:         "F",
				description: "apply the selected display filter",
				action:      t.applyDetailFilter,
			},
			{
				key:         "f",
				description: "prepare a filter from the selected detail",
				action:      t.prepareDetailFilter,
			},
			{
				key:         "C",
				description: "toggle the selected detail as a column",
				action:      t.toggleDetailColumn,
			},
		}
	case t.packetBytes:
		return "Packet Bytes", nil
	default:
		return "Current Pane", nil
	}
}

// globalKeybinds returns application-wide shortcuts.
func (t *TuiApp) globalKeybinds() []keybind {
	return []keybind{
		{
			key:         "q",
			description: "quit the application",
			action:      t.Stop,
		},
		{
			key:         "/",
			description: "focus the filter input",
			action:      func() { t.SetFocus(t.filter) },
		},
		{
			key:         "1",
			description: "focus the packet list",
			action:      func() { t.SetFocus(t.packetList) },
		},
		{
			key:         "2",
			description: "focus the packet details pane",
			action:      func() { t.SetFocus(t.details) },
		},
		{
			key:         "3",
			description: "focus the packet bytes pane",
			action:      func() { t.SetFocus(t.packetBytes) },
		},
		{
			key:         "Tab",
			description: "move focus to the next pane",
			action:      t.focusNextPane,
		},
		{
			key:         "Shift+Tab",
			description: "move focus to the previous pane",
			action:      t.focusPreviousPane,
		},
		{
			key:         "z",
			description: "toggle fullscreen for the focused pane",
			action:      t.toggleFullscreen,
		},
		{
			key:         "L",
			description: "switch to the next layout",
			action:      t.switchLayout,
		},
		{
			key:         "?",
			description: "show the keybinds popup",
			action:      t.showKeybindsModal,
		},
		{
			key:         "P",
			description: "switch between recent profiles",
			action:      t.ListProfiles,
		},
	}
}

// showKeybindsModal displays the focused pane's shortcuts above the global
// shortcuts. Selecting a shortcut closes the popup and applies its action.
func (t *TuiApp) showKeybindsModal() {
	if t.root == nil {
		return
	}

	// Remember which pane opened the popup so closing it restores focus.
	previousFocus := t.GetFocus()
	onClose := func() {
		t.root.RemovePage(keybindsPage)
		t.Application.SetFocus(previousFocus)
	}

	// Show the focused pane's shortcuts first, followed by global shortcuts.
	paneTitle, paneBindings := t.currentPaneKeybinds()
	globalBindings := t.globalKeybinds()

	// newList builds a bordered, titled list whose items run their keybind
	// action after closing the popup.
	newList := func(title string, bindings []keybind) *tview.List {
		list := tview.NewList().ShowSecondaryText(false)
		// Only highlight the selected item in the focused list, so switching
		// focus does not leave both lists with a highlighted row.
		list.SetSelectedFocusOnly(true)
		list.SetBorder(true)
		list.SetTitle(title)
		list.SetTitleAlign(tview.AlignLeft)
		for _, binding := range bindings {
			list.AddItem(keybindLabel(binding), "", 0, nil)
		}
		list.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
			onClose()
			if index >= 0 && index < len(bindings) {
				bindings[index].action()
			}
		})
		list.SetDoneFunc(onClose)

		return list
	}

	paneList := newList(paneTitle, paneBindings)
	globalList := newList("Global", globalBindings)

	// Focus the pane list when it has shortcuts, otherwise focus global. Track
	// the focused list so Tab and Shift+Tab can toggle between the two lists.
	paneFocused := len(paneBindings) > 0
	focusedList := globalList
	if paneFocused {
		focusedList = paneList
	}
	switchFocus := func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab:
			if len(paneBindings) == 0 {
				return nil
			}
			// Intercept Tab so it switches between the modal lists instead of
			// moving focus back to the main layout.
			if focusedList == paneList {
				focusedList = globalList
				t.Application.SetFocus(globalList)
			} else {
				focusedList = paneList
				t.Application.SetFocus(paneList)
			}
			return nil
		default:
			return event
		}
	}
	paneList.SetInputCapture(switchFocus)
	globalList.SetInputCapture(switchFocus)

	// Each list needs two rows for its border plus one row per shortcut. Keep
	// the pane list visible even when the focused pane has no shortcuts.
	paneHeight := max(len(paneBindings)+2, 3)
	globalHeight := len(globalBindings) + 2

	// Center the two lists in a 60-column wide grid over the main layout.
	grid := tview.NewGrid().
		SetColumns(0, 60, 0).
		SetRows(0, paneHeight, globalHeight, 0).
		AddItem(paneList, 1, 1, 1, 1, 0, 0, paneFocused).
		AddItem(globalList, 2, 1, 1, 1, 0, 0, !paneFocused)

	// Capture keys at the grid level so q closes the popup regardless of
	// which list currently has focus.
	grid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune && event.Rune() == 'q' {
			onClose()
			return nil
		}
		return event
	})

	t.root.AddPage(keybindsPage, grid, true, true)
}
