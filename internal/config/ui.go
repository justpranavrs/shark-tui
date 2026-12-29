package config

import "github.com/justpranavrs/tfin/internal/dto"

// Column configures a packet list column added at startup.
type Column struct {
	// FieldName is the display filter field name, e.g. "tcp.srcport".
	FieldName string `toml:"field_name"`
	// Title is the packet list column header.
	Title string `toml:"title"`
}

// UIConfig holds user interface configuration.
type UIConfig struct {
	// Layout holds pane layout settings.
	Layout LayoutConfig `toml:"layout"`
	// PacketList holds packet list settings.
	PacketList PacketListConfig `toml:"packet_list"`
	// Filter holds filter input settings.
	Filter FilterConfig `toml:"filter"`
}

// LayoutConfig holds pane layout settings.
type LayoutConfig struct {
	// Arrangement is the pane arrangement at startup.
	Arrangement dto.Arrangement `toml:"arrangement"`
	// Main is the main pane for arrangements that place one pane separately.
	Main dto.UIName `toml:"main"`
	// ExpandFocusedSidePanel expands the focused panel with the weight given in ExpandSidePanelWeight, creating an accordion effect.
	// If this is set to false, the default heights are set with PacketListProportion, PacketDetailsProportion and PacketBytesProportion.
	ExpandFocusedSidePanel bool `toml:"expand_focused_side_panel"`
	// ExpandSidePanelWeight is the weight of the expanded height in the focused panel, with respect to the other panels.
	ExpandSidePanelWeight int `toml:"expand_side_panel_weight"`
	// PacketListProportion is the default flex proportion for the packet list pane.
	PacketListProportion int `toml:"packet_list_proportion"`
	// PacketDetailsProportion is the default flex proportion for the packet details pane.
	PacketDetailsProportion int `toml:"packet_details_proportion"`
	// PacketBytesProportion is the default flex proportion for the packet bytes pane.
	PacketBytesProportion int `toml:"packet_bytes_proportion"`
}

// PacketListConfig holds packet list settings.
type PacketListConfig struct {
	// KeepRows must be greater than PrefetchRows.
	// PrefetchRows is the number of rows from the start or end of the
	// loaded window at which loading a new window begins.
	PrefetchRows int `toml:"prefetch_rows"`
	// WindowRows must be greater than KeepRows.
	// KeepRows is the number of rows kept behind the selection when
	// loading a new window above or below.
	KeepRows int `toml:"keep_rows"`
	// WindowRows is the number of packet rows in a loaded window.
	WindowRows int `toml:"window_rows"`
	// Columns configures the packet list columns added at startup. When empty,
	// sharkd's default columns are used.
	Columns []Column `toml:"columns"`
}

// FilterConfig holds filter input settings.
type FilterConfig struct {
	// DebounceMs is the delay in milliseconds before the filter input
	// text is checked with sharkd after a change.
	DebounceMs int `toml:"debounce_ms"`
}
