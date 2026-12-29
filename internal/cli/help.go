package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/justpranavrs/tfin/internal/config"
)

// SemVer is the current version of tfin in the semantic versioning format.
const SemVer = "0.0.1"

// PrintUsage writes the CLI usage and flag help text to w.
func PrintUsage(w io.Writer) {
	// Build a FlagSet so help text uses the registered flag descriptions.
	var options Options
	flagSet := newFlagSet(&options)

	_, _ = fmt.Fprintf(w, `Usage:
  %s [flags]

A terminal user interface for Wireshark using sharkd as its primary backend.

Flags:
`, ProgramName)

	for _, def := range flagDefinitions(&options) {
		// Read the description via the FlagSet metadata.
		flagInfo := flagSet.Lookup(def.names[0])
		names := make([]string, len(def.names))
		for i, name := range def.names {
			// Display single-letter flags with "-" and long flags with "--".
			if len(name) == 1 {
				names[i] = "-" + name
			} else {
				names[i] = "--" + name
			}
		}

		// Print the FlagSet usage description and align the alias column.
		_, _ = fmt.Fprintf(w, "  %-25s %s\n", strings.Join(names, ", "), flagInfo.Usage)
	}
}

// PrintVersion writes the application version to w.
func PrintVersion(w io.Writer) {
	_, _ = fmt.Fprintf(w, "%s v%s\n", ProgramName, SemVer)
}

// PrintDefaultConfig writes the default TOML configuration to w.
func PrintDefaultConfig(w io.Writer) {
	_, _ = io.WriteString(w, config.DefaultConfigTOML)
}

// PrintConfig writes the configuration file to w, or the default configuration
// when the file does not exist.
func PrintConfig(w io.Writer, filename string) error {
	data, err := config.ConfigFileContents(filename)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
