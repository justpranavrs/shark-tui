package tshark

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Packet holds the summary fields parsed from one tshark output line.
type Packet struct {
	Number      string
	Time        string
	Source      string
	Destination string
	Protocol    string
	Length      string
	Info        string
}

// Headers holds the table column headers matching Packet's fields.
var Headers = []string{"No.", "Time", "Source", "Destination", "Protocol", "Length", "Info"}

// Result holds the packets returned by a tshark read or the error encountered.
type Result struct {
	Packets []Packet
	Err     error
}

// ParseLine parses a single default-format tshark packet summary line.
func ParseLine(line string) (Packet, bool) {
	fields := strings.Fields(line)
	if len(fields) < 7 {
		return Packet{}, false
	}

	// Default tshark output places an arrow between source and destination.
	if fields[3] != "→" {
		return Packet{}, false
	}

	return Packet{
		Number:      fields[0],
		Time:        fields[1],
		Source:      fields[2],
		Destination: fields[4],
		Protocol:    fields[5],
		Length:      fields[6],
		Info:        strings.Join(fields[7:], " "),
	}, true
}

// ReadPackets runs tshark against the given capture filename and returns the
// parsed packet summaries.
func ReadPackets(ctx context.Context, filename string) ([]Packet, error) {
	cmd := exec.CommandContext(ctx, "tshark", "-r", filename)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return nil, fmt.Errorf("tshark failed: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("run tshark: %w", err)
	}

	return ParseOutput(string(output)), nil
}

// ParseOutput parses all valid packet summary lines from tshark output.
func ParseOutput(output string) []Packet {
	var packets []Packet

	for line := range strings.SplitSeq(output, "\n") {
		packet, ok := ParseLine(line)
		if !ok {
			// TODO: Handle unparseable tshark lines instead of silently skipping them.
			continue
		}
		packets = append(packets, packet)
	}

	return packets
}

// ReadPacketsAsync starts a goroutine that reads packets with tshark and sends
// the result on the returned channel. The channel is closed after one result.
func ReadPacketsAsync(ctx context.Context, filename string) <-chan Result {
	results := make(chan Result, 1)

	go func() {
		defer close(results)

		packets, err := ReadPackets(ctx, filename)
		results <- Result{
			Packets: packets,
			Err:     err,
		}
	}()

	return results
}
