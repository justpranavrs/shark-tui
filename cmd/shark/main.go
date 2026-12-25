package main

import (
	"context"
	"fmt"
	"os"

	"github.com/justpranavrs/shark-tui/internal/app"
	"github.com/justpranavrs/shark-tui/internal/cli"
	"github.com/justpranavrs/shark-tui/internal/config"
	"github.com/justpranavrs/shark-tui/internal/tshark"
)

// main is the entrypoint of shark. It parses CLI flags and either prints
// help/version information or launches the TUI application.
func main() {
	// Creates the context which declares the lifetime of the application.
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
		if !config.EnableTshark {
			exit(fmt.Errorf("list-interfaces is disabled because tshark is not enabled"))
		}
		output, err := tshark.ListInterfaces(ctx)
		if err != nil {
			exit(err)
		}
		fmt.Print(output)
		return
	}

	tuiApp, err := app.NewTuiApplication(ctx, options.ReadFile)
	if err != nil {
		exit(err)
	}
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
