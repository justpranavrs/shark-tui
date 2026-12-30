package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/justpranavrs/tfin/internal/ui"
)

// writeProfileTestConfig writes content to a config path relative to the tfin
// user config directory.
func writeProfileTestConfig(t *testing.T, relPath, content string) {
	t.Helper()

	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir() error = %v", err)
	}
	filename := filepath.Join(userConfigDir, "tfin", relPath)
	if err := os.MkdirAll(filepath.Dir(filename), 0o750); err != nil {
		t.Fatalf("create config directory: %v", err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
}

// TestCommandModalExecutesProfilesCommand verifies that :profiles <arg>
// switches to the named profile and that missing or unknown profiles show an
// error modal.
func TestCommandModalExecutesProfilesCommand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")

	writeProfileTestConfig(t, filepath.Join("profiles", "tcp", "config.toml"), `
		[ui.filter]
		debounce_ms = 900
	`)

	testCases := []struct {
		name         string
		text         string
		wantErr      bool
		wantProfile  string
		wantDebounce int
	}{
		{name: "switches profile", text: "profiles tcp", wantProfile: "tcp", wantDebounce: 900},
		{name: "missing profile", text: "profiles missing", wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tuiApp := newTestTuiApp(t)
			tuiApp.SetFocus(tuiApp.packetList)
			tuiApp.showCommandModal()

			modal, ok := tuiApp.root.GetPage(commandModalPage).(*ui.CommandModal)
			if !ok {
				t.Fatalf("command modal page = %T, want *ui.CommandModal", tuiApp.root.GetPage(commandModalPage))
			}
			modal.Input().SetText(tc.text)

			enter := tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)
			if remaining := tuiApp.handleCommandModalInputCapture(enter); remaining != nil {
				t.Fatal("handleCommandModalInputCapture(Enter) = event, want nil")
			}
			if tuiApp.root.HasPage(commandModalPage) {
				t.Fatal("Enter did not close the command modal")
			}
			if tc.wantErr {
				if !tuiApp.root.HasPage(errorPage) {
					t.Fatal("invalid profiles command did not open the error modal")
				}
				return
			}
			if tuiApp.root.HasPage(errorPage) {
				t.Fatalf("%s opened the error modal", tc.text)
			}
			if tuiApp.config.Profile != tc.wantProfile {
				t.Fatalf("Profile = %q, want %q", tuiApp.config.Profile, tc.wantProfile)
			}
			if tuiApp.config.UI.Filter.DebounceMs != tc.wantDebounce {
				t.Fatalf("DebounceMs = %d, want %d from profile", tuiApp.config.UI.Filter.DebounceMs, tc.wantDebounce)
			}
		})
	}
}
