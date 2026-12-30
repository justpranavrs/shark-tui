package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// defaultProfile is the reserved profile name that uses only the base config.
const defaultProfile = "default"

// ProfileConfig is the profile configuration of one profile in the application.
type ProfileConfig struct {
	// UI represents the settings for the User Interface.
	UI UIConfig `toml:"ui"`
}

// LoadProfileTuiApplicationConfig reads the base configuration from filename
// on top of the default configuration, then applies profile on top of it. The
// "default" profile uses the base configuration without applying a profile.
func LoadProfileTuiApplicationConfig(filename, profile string) (TuiAppConfig, error) {
	cfg, err := LoadBaseTuiApplicationConfig(filename)
	if err != nil {
		return TuiAppConfig{}, err
	}

	cfg.Profile = profile
	if err := LoadProfileConfig(profile, &cfg); err != nil {
		return TuiAppConfig{}, err
	}

	if err := ValidateTuiApplicationConfig(cfg); err != nil {
		return TuiAppConfig{}, err
	}
	return cfg, nil
}

// LoadProfileConfig decodes the config file for profile on top of cfg. Fields
// present in the profile file override those in cfg. The "default" profile is
// ignored and leaves cfg unchanged.
func LoadProfileConfig(profile string, cfg *TuiAppConfig) error {
	if profile == defaultProfile {
		return nil
	}

	filename, err := profileConfigFile(profile)
	if err != nil {
		return err
	}
	if err := decodeConfigFile(filename, &cfg.ProfileConfig); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf(
				"invalid profile: could not find config file for profile (%s)",
				profile,
			)
		}
		return err
	}
	return nil
}

// profileConfigFile returns the profile configuration file path. The "default"
// profile is handled by LoadProfileConfig before this function is called.
func profileConfigFile(profile string) (string, error) {
	if profile == "" {
		return "", fmt.Errorf("invalid profile: profile is not provided")
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("get user config dir: %w", err)
	}
	return filepath.Join(configDir, "tfin", "profiles", profile, "config.toml"), nil
}
