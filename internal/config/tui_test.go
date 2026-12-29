package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/pelletier/go-toml/v2"
)

// TestLoadTuiApplicationConfig checks that a config file overrides defaults
// and leaves unspecified fields untouched.
func TestLoadTuiApplicationConfig(t *testing.T) {
	t.Parallel()

	filename := filepath.Join(t.TempDir(), "config.toml")
	content := `
		[ui.layout]
		arrangement = "columns"
		main = "packet_details"
		expand_focused_side_panel = false
		packet_list_proportion = 50

		[ui.packet_list]
		prefetch_rows = 10
		keep_rows = 100
		window_rows = 500

		[[ui.packet_list.columns]]
		field_name = "tcp.srcport"
		title = "Source Port"

		[ui.filter]
		debounce_ms = 500
	`
	writeConfigFile(t, filename, content)

	cfg, err := LoadTuiApplicationConfig(filename)
	if err != nil {
		t.Fatalf("LoadTuiApplicationConfig() error = %v", err)
	}

	if cfg.UI.Layout.Arrangement != dto.ArrangementColumns {
		t.Fatalf("Arrangement = %q, want columns", cfg.UI.Layout.Arrangement)
	}
	if cfg.UI.Layout.Main != dto.UINamePacketDetails {
		t.Fatalf("Main = %q, want packet_details", cfg.UI.Layout.Main)
	}
	if cfg.UI.Layout.ExpandFocusedSidePanel {
		t.Fatal("ExpandFocusedSidePanel = true, want false")
	}
	if cfg.UI.Layout.PacketListProportion != 50 {
		t.Fatalf("PacketListProportion = %d, want 50", cfg.UI.Layout.PacketListProportion)
	}
	if cfg.UI.Layout.ExpandSidePanelWeight != 2 {
		t.Fatalf("ExpandSidePanelWeight = %d, want default 2", cfg.UI.Layout.ExpandSidePanelWeight)
	}
	if cfg.UI.Layout.PacketDetailsProportion != 35 {
		t.Fatalf("PacketDetailsProportion = %d, want default 35", cfg.UI.Layout.PacketDetailsProportion)
	}
	if cfg.UI.Layout.PacketBytesProportion != 30 {
		t.Fatalf("PacketBytesProportion = %d, want default 30", cfg.UI.Layout.PacketBytesProportion)
	}
	if cfg.UI.PacketList.PrefetchRows != 10 {
		t.Fatalf("PrefetchRows = %d, want 10", cfg.UI.PacketList.PrefetchRows)
	}
	if cfg.UI.PacketList.KeepRows != 100 {
		t.Fatalf("KeepRows = %d, want 100", cfg.UI.PacketList.KeepRows)
	}
	if cfg.UI.PacketList.WindowRows != 500 {
		t.Fatalf("WindowRows = %d, want 500", cfg.UI.PacketList.WindowRows)
	}
	if len(cfg.UI.PacketList.Columns) != 1 {
		t.Fatalf("len(Columns) = %d, want 1", len(cfg.UI.PacketList.Columns))
	}
	if cfg.UI.PacketList.Columns[0].FieldName != "tcp.srcport" || cfg.UI.PacketList.Columns[0].Title != "Source Port" {
		t.Fatalf("Columns[0] = %#v, want field tcp.srcport with title Source Port", cfg.UI.PacketList.Columns[0])
	}
	if cfg.UI.Filter.DebounceMs != 500 {
		t.Fatalf("DebounceMs = %d, want 500", cfg.UI.Filter.DebounceMs)
	}
}

// TestLoadTuiApplicationConfigDefaultPath checks loading from the user config
// directory and falling back to defaults when no file exists.
func TestLoadTuiApplicationConfigDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	cfg, err := LoadTuiApplicationConfig("")
	if err != nil {
		t.Fatalf("LoadTuiApplicationConfig(\"\") error = %v", err)
	}
	if cfg.UI.Layout.Arrangement != dto.ArrangementStacked {
		t.Fatalf("Arrangement = %q, want default stacked", cfg.UI.Layout.Arrangement)
	}
	if cfg.UI.Layout.Main != dto.UINamePacketList {
		t.Fatalf("Main = %q, want default packet_list", cfg.UI.Layout.Main)
	}
	if cfg.UI.Filter.DebounceMs != 300 {
		t.Fatalf("DebounceMs = %d, want default 300", cfg.UI.Filter.DebounceMs)
	}

	defaultConfig := filepath.Join(home, ".config", "tfin", "config.toml")
	writeConfigFile(t, defaultConfig, `
		[ui.packet_list]
		window_rows = 185
	`)

	cfg, err = LoadTuiApplicationConfig("")
	if err != nil {
		t.Fatalf("LoadTuiApplicationConfig(\"\") with default config error = %v", err)
	}
	if cfg.UI.PacketList.WindowRows != 185 {
		t.Fatalf("WindowRows = %d, want 185 from default config", cfg.UI.PacketList.WindowRows)
	}
}

// TestProfileConfigTOML checks that the profile selected by the initial configuration file
// reads the configuration from the profile and overrides it.
func TestProfileConfigTOML(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	configDir := filepath.Join(home, ".config", "tfin")

	filename := filepath.Join(configDir, "config.toml")
	content := `
		profile = "justpranavrs"

		[ui.layout]
		arrangement = "columns"
		main = "packet_details"
	`
	writeConfigFile(t, filename, content)

	profile := filepath.Join(configDir, "profiles", "justpranavrs", "config.toml")
	content = `
		[ui.layout]
		arrangement = "stacked"
	`
	writeConfigFile(t, profile, content)

	cfg, err := LoadTuiApplicationConfig("")
	if err != nil {
		t.Fatalf("LoadTuiApplicationConfig() error = %v", err)
	}

	if cfg.Profile != "justpranavrs" {
		t.Fatalf("Profile = %s, want justpranavrs", cfg.Profile)
	}
	if cfg.UI.Layout.Arrangement != dto.ArrangementStacked {
		t.Fatalf("Arrangement = %s, want stacked", cfg.UI.Layout.Arrangement)
	}
	if cfg.UI.Layout.Main != dto.UINamePacketDetails {
		t.Fatalf("Main = %s, want details", cfg.UI.Layout.Main)
	}

	filename = filepath.Join(configDir, "config.toml")
	content = `
		profile = "justpranav"
	`

	if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err = LoadTuiApplicationConfig("")
	if err == nil {
		t.Fatal("LoadTuiApplicationConfig() error = nil, want error for invalid profile")
	}
}

// TestDefaultConfigTOML checks that the printed default config matches the
// built-in default configuration.
func TestDefaultConfigTOML(t *testing.T) {
	t.Parallel()

	var cfg TuiAppConfig
	if err := toml.Unmarshal([]byte(DefaultConfigTOML), &cfg); err != nil {
		t.Fatalf("unmarshal DefaultConfigTOML: %v", err)
	}
	if want := NewTuiApplicationConfig(); !reflect.DeepEqual(cfg, want) {
		t.Fatalf("DefaultConfigTOML decoded to %#v, want %#v", cfg, want)
	}
}

// TestConfigFileContents checks that the config file is returned when present
// and the default configuration is returned when absent.
func TestConfigFileContents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	data, err := ConfigFileContents("")
	if err != nil {
		t.Fatalf("ConfigFileContents(\"\") error = %v", err)
	}
	if string(data) != DefaultConfigTOML {
		t.Fatal("ConfigFileContents(\"\") = default config, want DefaultConfigTOML")
	}

	defaultContent := `
		[ui.filter]
		debounce_ms = 150
	`
	defaultConfig := filepath.Join(home, ".config", "tfin", "config.toml")
	writeConfigFile(t, defaultConfig, defaultContent)

	data, err = ConfigFileContents("")
	if err != nil {
		t.Fatalf("ConfigFileContents(\"\") with default config error = %v", err)
	}
	if string(data) != defaultContent {
		t.Fatalf("ConfigFileContents(\"\") = %q, want default config file contents", data)
	}

	explicitConfig := filepath.Join(t.TempDir(), "explicit.toml")
	writeConfigFile(t, explicitConfig, `
		[ui.filter]
		debounce_ms = 150
	`)
	data, err = ConfigFileContents(explicitConfig)
	if err != nil {
		t.Fatalf("ConfigFileContents(explicit) error = %v", err)
	}
	if string(data) != `
		[ui.filter]
		debounce_ms = 150
	` {
		t.Fatalf("ConfigFileContents(explicit) = %q, want explicit config file contents", data)
	}

	missingConfig := filepath.Join(t.TempDir(), "missing.toml")
	data, err = ConfigFileContents(missingConfig)
	if err != nil {
		t.Fatalf("ConfigFileContents(missing) error = %v", err)
	}
	if string(data) != DefaultConfigTOML {
		t.Fatal("ConfigFileContents(missing) = default config, want DefaultConfigTOML")
	}
}

// TestLoadTuiApplicationConfigErrors checks that missing and malformed files
// return errors.
func TestLoadTuiApplicationConfigErrors(t *testing.T) {
	t.Parallel()

	if _, err := LoadTuiApplicationConfig(filepath.Join(t.TempDir(), "missing.toml")); err == nil {
		t.Fatal("LoadTuiApplicationConfig() error = nil, want error for missing file")
	}

	filename := filepath.Join(t.TempDir(), "invalid.toml")
	if err := os.WriteFile(filename, []byte("[ui"), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	if _, err := LoadTuiApplicationConfig(filename); err == nil {
		t.Fatal("LoadTuiApplicationConfig() error = nil, want error for invalid TOML")
	}

	filename = filepath.Join(t.TempDir(), "invalid-rows.toml")
	writeConfigFile(t, filename, `
		[ui.packet_list]
		prefetch_rows = 50
		keep_rows = 50
	`)
	if _, err := LoadTuiApplicationConfig(filename); err == nil {
		t.Fatal("LoadTuiApplicationConfig() error = nil, want error for keep_rows <= prefetch_rows")
	}

	filename = filepath.Join(t.TempDir(), "invalid-rows-extended.toml")
	writeConfigFile(t, filename, `
		[ui.packet_list]
		keep_rows = 50
		window_rows = 45
	`)
	if _, err := LoadTuiApplicationConfig(filename); err == nil {
		t.Fatal("LoadTuiApplicationConfig() error = nil, want error for window_rows <= keep_rows")
	}
}

// writeConfigFile creates parent directories and writes content to filename.
func writeConfigFile(t *testing.T, filename, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(filename), 0o750); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
}
