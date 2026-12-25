package tshark

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/justpranavrs/shark-tui/internal/dto"
)

// run executes tshark with the given arguments and returns its standard output.
func run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "tshark", args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return nil, fmt.Errorf("tshark failed: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("run tshark: %w", err)
	}

	return output, nil
}

// ListInterfaces returns the list of network interfaces reported by tshark.
func ListInterfaces(ctx context.Context) (string, error) {
	output, err := run(ctx, "-D")
	if err != nil {
		return "", err
	}

	return string(output), nil
}

// ReadPackets runs tshark against the given capture filename and returns the
// parsed packet summaries.
func ReadPackets(ctx context.Context, filename string, displayFilter string) ([]dto.Packet, error) {
	output, err := run(ctx, "-r", filename, "-Y", displayFilter)
	if err != nil {
		return nil, err
	}

	return ParseOutput(string(output)), nil
}

// ReadPacketsAsync reads packets in a goroutine and passes the result to
// onResult when tshark finishes.
func ReadPacketsAsync(ctx context.Context, filename string, displayFilter string, onResult func([]dto.Packet, error)) {
	go func() {
		packets, err := ReadPackets(ctx, filename, displayFilter)
		onResult(packets, err)
	}()
}
