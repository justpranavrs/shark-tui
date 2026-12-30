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
	ProfileConfig

	// Profile is the current profile of the user. Profiles are used to store multiple different configurations
	// and help switch between them based on the current scenario.
	// Configuration declared in the profile will override the configuration set in this file, excluding
	// profile itself which cannot be overidden from the profile file.
	// Profiles are set at `~/.config/tfin/profiles/<profile>` in Linux/Unix systems,
	// `~/Library/Application Support/tfin/profiles/<profile>` for MacOS and `%AppData%/tfin/profiles/<profile>` for Windows.
	Profile string `toml:"profile"`
}

// NewTuiApplicationConfig creates a TuiAppConfig with its default values.
func NewTuiApplicationConfig() TuiAppConfig {
	return TuiAppConfig{
		Profile: defaultProfile,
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
// directory config file is loaded when present. The configured profile, if
// any, is then decoded on top of the base configuration; the "default" profile
// uses only the base configuration.
func LoadTuiApplicationConfig(filename string) (TuiAppConfig, error) {
	cfg, err := LoadBaseTuiApplicationConfig(filename)
	if err != nil {
		return TuiAppConfig{}, err
	}

	if cfg.Profile != "" {
		if err := LoadProfileConfig(cfg.Profile, &cfg); err != nil {
			return TuiAppConfig{}, err
		}
	}

	if err := ValidateTuiApplicationConfig(cfg); err != nil {
		return TuiAppConfig{}, err
	}

	return cfg, nil
}

// LoadBaseTuiApplicationConfig reads the TOML configuration from filename on
// top of the default configuration without applying any profile. If filename
// is empty, the user config directory config file is loaded when present.
func LoadBaseTuiApplicationConfig(filename string) (TuiAppConfig, error) {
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

	return cfg, nil
}

// ValidateTuiApplicationConfig checks cross-field constraints in cfg.
func ValidateTuiApplicationConfig(cfg TuiAppConfig) error {
	if cfg.UI.PacketList.KeepRows <= cfg.UI.PacketList.PrefetchRows {
		return fmt.Errorf(
			"invalid config: keep_rows (%d) must be greater than prefetch_rows (%d)",
			cfg.UI.PacketList.KeepRows,
			cfg.UI.PacketList.PrefetchRows,
		)
	}

	if cfg.UI.PacketList.WindowRows <= cfg.UI.PacketList.KeepRows {
		return fmt.Errorf(
			"invalid config: window_rows (%d) must be greater than keep_rows (%d)",
			cfg.UI.PacketList.WindowRows,
			cfg.UI.PacketList.KeepRows,
		)
	}

	return nil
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

// decodeConfigFile reads and decodes filename into cfg.
func decodeConfigFile[T any](filename string, cfg *T) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", filename, err)
	}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("decode config file %q: %w", filename, err)
	}
	return nil
}
