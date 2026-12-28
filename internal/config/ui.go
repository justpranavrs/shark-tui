package config

// Column configures a packet list column added at startup.
type Column struct {
	// FieldName is the display filter field name, e.g. "tcp.srcport".
	FieldName string
	// Title is the packet list column header.
	Title string
}

// UIConfig holds user interface configuration.
type UIConfig struct {
	// Layout holds pane layout settings.
	Layout LayoutConfig
	// PacketList holds packet list settings.
	PacketList PacketListConfig
	// Filter holds filter input settings.
	Filter FilterConfig
}

// LayoutConfig holds pane layout settings.
type LayoutConfig struct {
	// ExpandFocusedSidePanel expands the focused panel with the weight given in ExpandSidePanelWeight, creating an accordian effect.
	// If this is set to false, the default heights are set with PacketListProportion, PacketDetailsProportion and PacketBytesProportion.
	ExpandFocusedSidePanel bool
	// ExpandSidePanelWeight is the weight of the expanded height in the focused panel, with respect to the other panels.
	ExpandSidePanelWeight int
	// PacketListProportion is the default flex proportion for the packet list pane.
	PacketListProportion int
	// PacketDetailsProportion is the default flex proportion for the packet details pane.
	PacketDetailsProportion int
	// PacketBytesProportion is the default flex proportion for the packet bytes pane.
	PacketBytesProportion int
}

// PacketListConfig holds packet list settings.
type PacketListConfig struct {
	// KeepRows must be greater than PrefetchRows.
	// PrefetchRows is the number of rows from the start or end of the
	// loaded window at which loading a new window begins.
	PrefetchRows int
	// KeepRows is the number of rows kept behind the selection when
	// loading a new window above or below.
	KeepRows int
	// WindowRows is the number of packet rows in a loaded window.
	WindowRows int
	// Columns configures the packet list columns added at startup. When empty,
	// sharkd's default columns are used.
	Columns []Column
}

// FilterConfig holds filter input settings.
type FilterConfig struct {
	// DebounceMs is the delay in milliseconds before the filter input
	// text is checked with sharkd after a change.
	DebounceMs int
}
