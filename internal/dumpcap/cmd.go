package dumpcap

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// run executes dumpcap with the given arguments and returns its standard output.
func run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "dumpcap", args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return nil, fmt.Errorf("dumpcap failed: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("run dumpcap: %w", err)
	}

	return output, nil
}

// ListInterfaces returns the list of network interfaces reported by dumpcap.
func ListInterfaces(ctx context.Context) (string, error) {
	output, err := run(ctx, "-D")
	if err != nil {
		return "", err
	}

	return string(output), nil
}
