package app

import (
	"fmt"
	"strings"
)

// prepareFilterOption identifies an option in the prepare filter menu.
type prepareFilterOption string

const (
	prepareFilterSelected       prepareFilterOption = "Selected"
	prepareFilterNotSelected    prepareFilterOption = "Not Selected"
	prepareFilterAndSelected    prepareFilterOption = "...and Selected"
	prepareFilterOrSelected     prepareFilterOption = "...or Selected"
	prepareFilterAndNotSelected prepareFilterOption = "...and not Selected"
	prepareFilterOrNotSelected  prepareFilterOption = "...or not Selected"
)

// prepareFilterOptions returns all prepare filter menu options in display order.
func prepareFilterOptions() []prepareFilterOption {
	return []prepareFilterOption{
		prepareFilterSelected,
		prepareFilterNotSelected,
		prepareFilterAndSelected,
		prepareFilterOrSelected,
		prepareFilterAndNotSelected,
		prepareFilterOrNotSelected,
	}
}

// ApplyDisplayFilter applies the display filter and then loads the packets.
// It then adds to the filterHistory.
func (t *TuiApp) ApplyDisplayFilter(displayFilter string) error {
	t.filter.SetDisplayFilter(displayFilter)
	t.RefreshWindow()
	if t.filterHistory != nil {
		return t.filterHistory.Append(displayFilter)
	}
	return nil
}

// showPrepareFilterModal displays a menu for preparing a filter based on the
// selected detail filter. Choosing an option updates the filter text without
// applying it.
func (t *TuiApp) showPrepareFilterModal(selected string) {
	current := t.filter.GetText()
	options := prepareFilterOptions()
	labels := make([]string, len(options))
	for i, option := range options {
		labels[i] = string(option)
	}

	onSelect := func(index int) {
		t.filter.SetText(prepareFilter(options[index], current, selected))
		t.SetFocus(t.filter)
	}

	t.showListModal("Prepare Filter", labels, onSelect)
}

// prepareFilter builds the display filter for the given prepare filter menu
// option, combining current with selected when the option uses a logical
// operator.
func prepareFilter(option prepareFilterOption, current, selected string) string {
	notSelected := "!(" + selected + ")"
	switch option {
	case prepareFilterSelected:
		return selected
	case prepareFilterNotSelected:
		return notSelected
	case prepareFilterAndSelected:
		return combineFilters(current, "&&", selected)
	case prepareFilterOrSelected:
		return combineFilters(current, "||", selected)
	case prepareFilterAndNotSelected:
		return combineFilters(current, "&&", notSelected)
	case prepareFilterOrNotSelected:
		return combineFilters(current, "||", notSelected)
	default:
		return selected
	}
}

// combineFilters joins current and expression with operator, returning
// expression alone when current is empty.
func combineFilters(current, operator, expression string) string {
	current = strings.TrimSpace(current)
	if current == "" {
		return expression
	}

	return fmt.Sprintf("(%s) %s (%s)", current, operator, expression)
}
