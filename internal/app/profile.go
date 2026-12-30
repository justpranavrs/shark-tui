package app

import (
	"fmt"

	"github.com/justpranavrs/tfin/internal/config"
)

// SwitchProfile reloads the base configuration and applies the named profile
// on top of it.
func (t *TuiApp) SwitchProfile(profile string) error {
	cfg, err := config.LoadProfileTuiApplicationConfig(t.configFile, profile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	t.config = cfg
	t.reloadLayout()
	return nil
}
