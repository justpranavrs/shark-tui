package config

// TuiAppConfig is the root configuration of the TUI application.
type TuiAppConfig struct {
	// Settings for the User Interface.
	UI UIConfig
}

// NewTuiApplicationConfig creates a TuiAppConfig with its default values.
func NewTuiApplicationConfig() TuiAppConfig {
	return TuiAppConfig{
		UI: UIConfig{
			Layout: LayoutConfig{
				ExpandFocusedSidePanel:  true,
				ExpandSidePanelWeight:   2,
				PacketListProportion:    35,
				PacketDetailsProportion: 35,
				PacketBytesProportion:   30,
			},
			PacketList: PacketListConfig{
				PrefetchRows: 20,
				KeepRows:     90,
				WindowRows:   200,
				Columns:      []Column{},
			},
			Filter: FilterConfig{
				DebounceMs: 300,
			},
		},
	}
}
