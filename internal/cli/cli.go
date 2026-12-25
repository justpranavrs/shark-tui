package cli

import (
	"flag"
	"io"
)

// ProgramName is the canonical name of the application and CLI binary.
const ProgramName = "shark"

// Options holds the command-line options parsed for shark.
type Options struct {
	// ShowVersion requests version output when -v/--version is provided.
	ShowVersion bool
	// ShowHelp requests help output when -h/--help is provided.
	ShowHelp bool
	// ListInterfaces requests the list of all network interfaces,
	// including virtual interfaces.
	ListInterfaces bool
	// ReadFile is the capture filename provided with -r/--read-file.
	ReadFile string
	// DisplayFilter is the preferred filter for the packets in
	// wireshark display filter syntax provided with -Y/--display-filter.
	DisplayFilter string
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
			names:       []string{"v", "version"},
			description: "show version information",
			boolTarget:  &options.ShowVersion,
		},
		{
			names:       []string{"D", "list-interfaces"},
			description: "show the list of all interfaces (if tshark is enabled)",
			boolTarget:  &options.ListInterfaces,
		},
		{
			names:        []string{"r", "read-file"},
			description:  "read packets from a capture file",
			stringTarget: &options.ReadFile,
		},
		{
			names:        []string{"Y", "display-filter"},
			description:  "packet displaY filter as in wireshark display filter syntax",
			stringTarget: &options.DisplayFilter,
		},
	}
}

// newFlagSet creates a FlagSet with every alias from flagDefinitions
// registered. The same target and description are reused for each alias of a
// logical flag.
func newFlagSet(options *Options) *flag.FlagSet {
	flagSet := flag.NewFlagSet(ProgramName, flag.ContinueOnError)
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
