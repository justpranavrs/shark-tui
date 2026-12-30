package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/justpranavrs/tfin/internal/dto"
)

// TestProfileConfigTOML checks that the profile selected by the initial configuration file
// reads the configuration from the profile and overrides it.
func TestProfileConfigTOML(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	// Resolve directory with respect to the OS.
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir() error = %v", err)
	}
	configDir := filepath.Join(userConfigDir, "tfin")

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

	writeConfigFile(t, filename, `
		profile = "default"

		[ui.layout]
		arrangement = "columns"
		main = "packet_details"
	`)
	writeConfigFile(t, filepath.Join(configDir, "profiles", "default", "config.toml"), `
		[ui.layout]
		arrangement = "stacked"
	`)

	cfg, err = LoadTuiApplicationConfig("")
	if err != nil {
		t.Fatalf("LoadTuiApplicationConfig() with default profile error = %v", err)
	}
	if cfg.Profile != "default" {
		t.Fatalf("Profile = %q, want default", cfg.Profile)
	}
	if cfg.UI.Layout.Arrangement != dto.ArrangementColumns {
		t.Fatalf("Arrangement = %q, want base columns", cfg.UI.Layout.Arrangement)
	}
}

// TestLoadProfileTuiApplicationConfig checks that the named profile overrides
// the base config and that invalid profiles are rejected.
func TestLoadProfileTuiApplicationConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir() error = %v", err)
	}
	configDir := filepath.Join(userConfigDir, "tfin")

	writeConfigFile(t, filepath.Join(configDir, "config.toml"), `
		profile = "first"

		[ui.layout]
		arrangement = "columns"
		main = "packet_details"
	`)
	writeConfigFile(t, filepath.Join(configDir, "profiles", "second", "config.toml"), `
		[ui.layout]
		arrangement = "stacked"

		[ui.packet_list]
		window_rows = 500
	`)

	cfg, err := LoadProfileTuiApplicationConfig("", "second")
	if err != nil {
		t.Fatalf("LoadProfileTuiApplicationConfig(second) error = %v", err)
	}
	if cfg.Profile != "second" {
		t.Fatalf("Profile = %q, want second", cfg.Profile)
	}
	if cfg.UI.Layout.Arrangement != dto.ArrangementStacked {
		t.Fatalf("Arrangement = %q, want stacked from profile", cfg.UI.Layout.Arrangement)
	}
	if cfg.UI.Layout.Main != dto.UINamePacketDetails {
		t.Fatalf("Main = %q, want packet_details from base", cfg.UI.Layout.Main)
	}
	if cfg.UI.PacketList.WindowRows != 500 {
		t.Fatalf("WindowRows = %d, want 500 from profile", cfg.UI.PacketList.WindowRows)
	}

	writeConfigFile(t, filepath.Join(configDir, "profiles", "default", "config.toml"), `
		[ui.layout]
		arrangement = "stacked"

		[ui.packet_list]
		window_rows = 500
	`)

	cfg, err = LoadProfileTuiApplicationConfig("", "default")
	if err != nil {
		t.Fatalf("LoadProfileTuiApplicationConfig(default) error = %v", err)
	}
	if cfg.Profile != "default" {
		t.Fatalf("Profile = %q, want default", cfg.Profile)
	}
	if cfg.UI.Layout.Arrangement != dto.ArrangementColumns {
		t.Fatalf("Arrangement = %q, want base columns", cfg.UI.Layout.Arrangement)
	}
	if cfg.UI.Layout.Main != dto.UINamePacketDetails {
		t.Fatalf("Main = %q, want packet_details from base", cfg.UI.Layout.Main)
	}
	if cfg.UI.PacketList.WindowRows != 200 {
		t.Fatalf("WindowRows = %d, want 200 from base", cfg.UI.PacketList.WindowRows)
	}

	if _, err := LoadProfileTuiApplicationConfig("", "missing"); err == nil {
		t.Fatal("LoadProfileTuiApplicationConfig(missing) error = nil, want error")
	}
	if _, err := LoadProfileTuiApplicationConfig("", ""); err == nil {
		t.Fatal("LoadProfileTuiApplicationConfig(empty) error = nil, want error")
	}
}
