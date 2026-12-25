package tshark

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"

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

// ReadPackets runs tshark summaries, verbose details, and hex dumps concurrently
// against the given capture filename, waiting for all three before combining
// them into packets.
func ReadPackets(ctx context.Context, filename, displayFilter string) ([]dto.Packet, error) {
	var waitGroup sync.WaitGroup
	var infos []dto.PacketInfo
	var details, bytes []string
	var infosErr, detailsErr, bytesErr error

	waitGroup.Add(3)

	go func() {
		defer waitGroup.Done()
		output, err := run(ctx, "-r", filename, "-Y", displayFilter)
		if err != nil {
			infosErr = err
			return
		}
		infos = ParseOutput(string(output))
	}()

	go func() {
		defer waitGroup.Done()
		output, err := run(ctx, "-r", filename, "-Y", displayFilter, "-V")
		if err != nil {
			detailsErr = err
			return
		}
		details = ParseDetails(string(output))
	}()

	go func() {
		defer waitGroup.Done()
		output, err := run(ctx, "-r", filename, "-Y", displayFilter, "-x")
		if err != nil {
			bytesErr = err
			return
		}
		bytes = ParseBytes(string(output))
	}()

	waitGroup.Wait()

	if infosErr != nil {
		return nil, infosErr
	}
	if detailsErr != nil {
		return nil, detailsErr
	}
	if bytesErr != nil {
		return nil, bytesErr
	}

	if len(details) != len(infos) || len(bytes) != len(infos) {
		return nil, fmt.Errorf("tshark output mismatch: %d summaries, %d details, %d byte dumps", len(infos), len(details), len(bytes))
	}

	packets := make([]dto.Packet, len(infos))
	for i, info := range infos {
		packets[i] = dto.Packet{
			Info:    info,
			Details: details[i],
			Bytes:   bytes[i],
		}
	}

	return packets, nil
}

// ReadPacketsAsync reads packets in a goroutine and passes the result to
// onResult when tshark finishes.
func ReadPacketsAsync(ctx context.Context, filename, displayFilter string, onResult func([]dto.Packet, error)) {
	go func() {
		packets, err := ReadPackets(ctx, filename, displayFilter)
		onResult(packets, err)
	}()
}
