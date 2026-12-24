package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/justpranavrs/shark-tui/internal/config"
)

// Options holds the command-line options parsed for shark.
type Options struct {
	// ShowVersion requests version output when -v/--version is provided.
	ShowVersion bool
	// ShowHelp requests help output when -h/--help is provided.
	ShowHelp bool
	// ReadFile is the capture filename provided with -r/--read-file.
	ReadFile string
}

// flagDef describes one logical CLI flag and all its aliases. Keeping the
// alias names, description, and target together lets flag registration and
// generated help text use the same definition.
type flagDef struct {
	names        []string // flag names and its aliases
	description  string   // usage description stored in the FlagSet for help
	boolTarget   *bool    // Options bool field updated when the flag is present
	stringTarget *string  // Options string field updated when the flag is present
}

// flagDefinitions returns the complete set of CLI flags supported by shark.
func flagDefinitions(options *Options) []flagDef {
	return []flagDef{
		{
			names:       []string{"h", "help"},
			description: "show help information",
			boolTarget:  &options.ShowHelp,
		},
		{
			names:        []string{"r", "read-file"},
			description:  "read packets from a capture file",
			stringTarget: &options.ReadFile,
		},
		{
			names:       []string{"v", "version"},
			description: "show version information",
			boolTarget:  &options.ShowVersion,
		},
	}
}

// newFlagSet creates a FlagSet with every alias from flagDefinitions
// registered. The same target and description are reused for each alias of a
// logical flag.
func newFlagSet(options *Options) *flag.FlagSet {
	flagSet := flag.NewFlagSet(config.ProgramName, flag.ContinueOnError)
	// Suppress flag's default error/usage output so the caller controls it.
	flagSet.SetOutput(io.Discard)

	for _, def := range flagDefinitions(options) {
		for _, name := range def.names {
			// Register bool and string flags with their corresponding target.
			switch {
			case def.boolTarget != nil:
				flagSet.BoolVar(def.boolTarget, name, false, def.description)
			case def.stringTarget != nil:
				flagSet.StringVar(def.stringTarget, name, "", def.description)
			}
		}
	}

	return flagSet
}

// Parse parses the command-line arguments without the program name and
// returns the requested CLI options.
func Parse(args []string) (Options, error) {
	var options Options
	flagSet := newFlagSet(&options)

	if err := flagSet.Parse(args); err != nil {
		return Options{}, err
	}

	return options, nil
}

// PrintUsage writes the CLI usage and flag help text to w.
func PrintUsage(w io.Writer) {
	// Build a FlagSet so help text uses the registered flag descriptions.
	var options Options
	flagSet := newFlagSet(&options)

	_, _ = fmt.Fprintf(w, `Usage:
  %s [flags]

A terminal user interface for Wireshark using tshark as backend.

Flags:
`, config.ProgramName)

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
		_, _ = fmt.Fprintf(w, "  %-18s %s\n", strings.Join(names, ", "), flagInfo.Usage)
	}
}

// PrintVersion writes the application version to w.
func PrintVersion(w io.Writer) {
	_, _ = fmt.Fprintf(w, "%s v%s\n", config.ProgramName, config.SemVer)
}
