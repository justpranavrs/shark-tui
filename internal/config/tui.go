package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/justpranavrs/tfin/internal/dto"
	"github.com/pelletier/go-toml/v2"
)

// TuiAppConfig is the root configuration of the TUI application.
type TuiAppConfig struct {
	// Profile is the current profile of the user. Profiles are used to store multiple different configurations
	// and help switch between them based on the current scenario.
	// Configuration declared in the profile will override the configuration set in this file, excluding
	// profile itself which cannot be overidden from the profile file.
	// Profiles are set at `~/.config/tfin/profiles/<profile>` in Linux/Unix systems,
	// `~/Library/Application Support/tfin/profiles/<profile>` for MacOS and `%AppData%/tfin/profiles/<profile>` for Windows.
	Profile string `toml:"profile"`
	// UI represents the settings for the User Interface.
	UI UIConfig `toml:"ui"`
}

// NewTuiApplicationConfig creates a TuiAppConfig with its default values.
func NewTuiApplicationConfig() TuiAppConfig {
	return TuiAppConfig{
		UI: UIConfig{
			Layout: LayoutConfig{
				Arrangement:             dto.ArrangementStacked,
				Main:                    dto.UINamePacketList,
				ExpandFocusedSidePanel:  false,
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

// LoadTuiApplicationConfig reads the TOML configuration from filename on top
// of the default configuration. If filename is empty, the user config
// directory config file is loaded when present.
func LoadTuiApplicationConfig(filename string) (TuiAppConfig, error) {
	cfg := NewTuiApplicationConfig()

	explicit := filename != ""
	var err error

	if !explicit {
		filename, err = defaultConfigFile()
		if err != nil {
			return TuiAppConfig{}, err
		}
	}

	if err := decodeConfigFile(filename, &cfg); err != nil {
		if !explicit && errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return TuiAppConfig{}, err
	}

	if cfg.Profile != "" {
		filename, err = profileConfigFile(cfg.Profile)
		if err != nil {
			return TuiAppConfig{}, err
		}
		if err := decodeConfigFile(filename, &cfg); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return TuiAppConfig{}, fmt.Errorf(
					"invalid profile: could not find config file for profile (%s)",
					cfg.Profile,
				)
			}
			return TuiAppConfig{}, err
		}
	}

	if cfg.UI.PacketList.KeepRows <= cfg.UI.PacketList.PrefetchRows {
		return TuiAppConfig{}, fmt.Errorf(
			"invalid config: keep_rows (%d) must be greater than prefetch_rows (%d)",
			cfg.UI.PacketList.KeepRows,
			cfg.UI.PacketList.PrefetchRows,
		)
	}

	if cfg.UI.PacketList.WindowRows <= cfg.UI.PacketList.KeepRows {
		return TuiAppConfig{}, fmt.Errorf(
			"invalid config: window_rows (%d) must be greater than keep_rows (%d)",
			cfg.UI.PacketList.WindowRows,
			cfg.UI.PacketList.KeepRows,
		)
	}

	return cfg, nil
}

// ConfigFileContents returns the contents of filename when provided, or of the
// default config file when filename is empty. If the file does not exist, the
// default configuration TOML is returned.
func ConfigFileContents(filename string) ([]byte, error) {
	if filename == "" {
		var err error
		filename, err = defaultConfigFile()
		if err != nil {
			return nil, err
		}
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []byte(DefaultConfigTOML), nil
		}
		return nil, fmt.Errorf("read config file %q: %w", filename, err)
	}
	return data, nil
}

// defaultConfigFile returns the default configuration file path.
func defaultConfigFile() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get user config dir: %w", err)
	}
	return filepath.Join(configDir, "tfin", "config.toml"), nil
}

// profileConfigFile returns the profile configuration file path.
func profileConfigFile(profile string) (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get user config dir: %w", err)
	}
	return filepath.Join(configDir, "tfin", "profiles", profile, "config.toml"), nil
}

// decodeConfigFile reads and decodes filename into cfg.
func decodeConfigFile(filename string, cfg *TuiAppConfig) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", filename, err)
	}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("decode config file %q: %w", filename, err)
	}
	return nil
}
