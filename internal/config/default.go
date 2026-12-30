package config

// DefaultConfigTOML is the default configuration printed by --print-default-config.
const DefaultConfigTOML = `
# Current profile of the user. Profiles are used to store multiple different configurations
# and help switch between them based on the current scenario.
# Configuration declared in the profile will override the configuration set in this file, excluding
# profile itself which cannot be overidden from the profile file.
# Profiles are set at "~/.config/tfin/profiles/<profile>" in Linux/Unix systems, 
# "~/Library/Application Support/tfin/profiles/<profile>" for MacOS and "%AppData%/tfin/profiles/<profile>" for Windows.
profile = "default"

[ui.layout]
# Pane arrangement at startup.
# Options: "stacked", "columns", "main_top", "main_bottom", "main_left", "main_right"
arrangement = "stacked"

# Main pane used by arrangements that place one pane separately.
# Options: "packet_list", "packet_details", "packet_bytes"
main = "packet_list"

# Expand the focused side panel with the weight below, creating an accordion effect.
# When false, the flex proportions below are used instead.
expand_focused_side_panel = false

# Weight of the expanded focused panel relative to the other panels.
expand_side_panel_weight = 2

# Default flex proportions for each pane when expand_focused_side_panel is false.
packet_list_proportion = 35
packet_details_proportion = 35
packet_bytes_proportion = 30

[ui.packet_list]
# Number of rows from the start or end of the loaded window at which
# loading a new window begins. Must be less than keep_rows.
prefetch_rows = 20

# Number of rows kept behind the selection when loading a new window
# above or below. Must be greater than prefetch_rows.
keep_rows = 90

# Number of packet rows in a loaded window.
window_rows = 200

# Custom packet list columns added at startup.
# When empty, sharkd's default columns are used.
# Each column is defined with a [[ui.packet_list.columns]] table:
# [[ui.packet_list.columns]]
# field_name = "tcp.srcport"
# title = "Source Port"
columns = []

[ui.filter]
# Delay in milliseconds before the filter input text is checked with sharkd
# after a change.
debounce_ms = 300
`
