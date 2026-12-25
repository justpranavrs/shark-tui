package main

import (
	"context"
	"fmt"
	"os"

	"github.com/justpranavrs/shark-tui/internal/app"
	"github.com/justpranavrs/shark-tui/internal/cli"
	"github.com/justpranavrs/shark-tui/internal/tshark"
)

// main is the entrypoint of shark. It parses CLI flags and either prints
// help/version information or launches the TUI application.
func main() {
	// Creates the context which declares the lifetime of the tshark backend.
	// Cancels the context when this function returns.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	options, err := cli.Parse(os.Args[1:])
	if err != nil {
		cli.PrintUsage(os.Stderr)
		exit(err)
	}

	switch {
	case options.ShowHelp:
		cli.PrintUsage(os.Stdout)
		return
	case options.ShowVersion:
		cli.PrintVersion(os.Stdout)
		return
	case options.ListInterfaces:
		output, err := tshark.ListInterfaces(ctx)
		if err != nil {
			exit(err)
		}
		fmt.Print(output)
		return
	}

	tuiApp := app.NewTuiApplication(ctx, options.ReadFile)
	tuiApp.LoadPackets(options.DisplayFilter)
	if err := tuiApp.Run(); err != nil {
		exit(err)
	}
}

// exit prints the error and then exits the program.
func exit(err error) {
	fmt.Fprintf(os.Stderr, "shark: %v\n", err)
	os.Exit(1)
}
