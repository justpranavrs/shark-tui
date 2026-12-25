package tshark

import (
	"strings"

	"github.com/justpranavrs/shark-tui/internal/dto"
)

// ParseLine parses one default-format tshark summary line by splitting it on
// whitespace. The line must have at least 7 fields, and the 4th field (index 3)
// must be the source-to-destination arrow.
func ParseLine(line string) (dto.PacketInfo, bool) {
	fields := strings.Fields(line)
	if len(fields) < 7 {
		return dto.PacketInfo{}, false
	}

	// Default tshark output places an arrow between source and destination.
	if fields[3] != "→" {
		return dto.PacketInfo{}, false
	}

	return dto.PacketInfo{
		Number:      fields[0],
		Time:        fields[1],
		Source:      fields[2],
		Destination: fields[4],
		Protocol:    fields[5],
		Length:      fields[6],
		Info:        strings.Join(fields[7:], " "),
	}, true
}

// ParseOutput splits summary output by newline and parses each line with
// ParseLine, skipping lines that are not valid packet summaries.
func ParseOutput(output string) []dto.PacketInfo {
	var packets []dto.PacketInfo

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

// ParseDetails splits verbose tshark (-V) output into one detail block per
// packet. It reads the output line by line, starts a new block when a line has
// the "Frame " prefix, and ignores lines before the first frame header. Lines
// within a block are preserved in order and trailing newlines are trimmed.
func ParseDetails(output string) []string {
	var details []string
	var current strings.Builder
	started := false

	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "Frame ") {
			if started {
				details = append(details, strings.TrimRight(current.String(), "\n"))
				current.Reset()
			}
			started = true
		}

		if started {
			current.WriteString(line)
			current.WriteByte('\n')
		}
	}

	if started {
		details = append(details, strings.TrimRight(current.String(), "\n"))
	}

	return details
}

// ParseBytes splits tshark (-x) hex dump output into one block per packet. It
// reads the output line by line, collects contiguous non-empty lines into a
// block, and closes the block on a blank line. Empty blocks are skipped.
func ParseBytes(output string) []string {
	var bytes []string
	var current strings.Builder

	for line := range strings.SplitSeq(output, "\n") {
		if line == "" {
			if current.Len() > 0 {
				bytes = append(bytes, strings.TrimRight(current.String(), "\n"))
				current.Reset()
			}
			continue
		}

		current.WriteString(line)
		current.WriteByte('\n')
	}

	if current.Len() > 0 {
		bytes = append(bytes, strings.TrimRight(current.String(), "\n"))
	}

	return bytes
}
