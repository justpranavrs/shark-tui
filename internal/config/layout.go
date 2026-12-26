package config

// Default layout proportions for the bottom panes.
const (
	// ExpandFocusedSidePanel expands the focused panel with the weight given in ExpandSidePanelWeight, creating an accordian effect.
	// If this is set to false, the default heights are set with PacketListProportion, PacketDetailsProportion and PacketBytesProportion.
	ExpandFocusedSidePanel = true
	// ExpandSidePanelWeight is the weight of the expanded height in the focused panel, with respect to the other panels
	ExpandSidePanelWeight = 2
	// PacketListProportion is the default flex proportion for the packet list pane.
	PacketListProportion = 35
	// PacketDetailsProportion is the default flex proportion for the packet details pane.
	PacketDetailsProportion = 35
	// PacketBytesProportion is the default flex proportion for the packet bytes pane.
	PacketBytesProportion = 30
)

// Packet list virtual table window settings.
// PacketListKeepRows must be greater than PacketListPrefetchRows.
const (
	// PacketListPrefetchRows is the number of rows from the start or end of the
	// loaded window at which loading a new window begins.
	PacketListPrefetchRows = 20
	// PacketListKeepRows is the number of rows kept behind the selection when
	// loading a new window above or below.
	PacketListKeepRows = 90
	// PacketListWindowRows is the derived number of packet rows in a loaded window.
	PacketListWindowRows = 2*PacketListKeepRows + PacketListPrefetchRows
)
