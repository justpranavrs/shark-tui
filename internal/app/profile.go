package app

import (
	"fmt"

	"github.com/justpranavrs/tfin/internal/config"
)

// ListProfile lists the recently used profiles in a list modal.
func (t *TuiApp) ListProfiles() {
	if t.profileHistory == nil {
		t.showErrorModal(fmt.Errorf("list profiles: could not find profile history"))
		return
	}

	profiles := t.profileHistory.Items()
	onSelect := func(selected int) {
		if err := t.SwitchProfile(profiles[selected]); err != nil {
			t.showErrorModal(err)
		}
	}

	t.showListModal("Recent Profiles", profiles, onSelect)
}

// SwitchProfile reloads the base configuration and applies the named profile
// on top of it.
func (t *TuiApp) SwitchProfile(profile string) error {
	cfg, err := config.LoadProfileTuiApplicationConfig(t.configFile, profile)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	t.config = cfg
	t.reloadLayout()
	if t.profileHistory != nil {
		return t.profileHistory.Append(profile)
	}
	return nil
}
