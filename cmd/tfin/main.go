package main

import (
	"context"
	"fmt"
	"os"

	"github.com/justpranavrs/tfin/internal/app"
	"github.com/justpranavrs/tfin/internal/cli"
	"github.com/justpranavrs/tfin/internal/dumpcap"
)

// main is the entrypoint of tfin. It parses CLI flags and either prints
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
	case options.PrintDefaultConfig:
		cli.PrintDefaultConfig(os.Stdout)
		return
	case options.PrintConfig:
		if err := cli.PrintConfig(os.Stdout, options.ConfigFile); err != nil {
			exit(err)
		}
		return
	case options.ListInterfaces:
		output, err := dumpcap.ListInterfaces(ctx)
		if err != nil {
			exit(err)
		}
		fmt.Print(output)
		return
	}

	tuiApp, err := app.NewTuiApplication(ctx, options.ReadFile, options.DisplayFilter, options.ConfigFile)
	if err != nil {
		exit(err)
	}
	// Start with a fresh load of the first packet window.
	tuiApp.RefreshWindow()
	if err := tuiApp.Run(); err != nil {
		exit(err)
	}
}

// exit prints the error and then exits the program.
func exit(err error) {
	fmt.Fprintf(os.Stderr, "%s: %v\n", cli.ProgramName, err)
	os.Exit(1)
}
