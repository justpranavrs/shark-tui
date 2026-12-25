package tshark

import (
	"strings"

	"github.com/justpranavrs/shark-tui/internal/dto"
)

// ParseLine parses a single default-format tshark packet summary line.
func ParseLine(line string) (dto.Packet, bool) {
	fields := strings.Fields(line)
	if len(fields) < 7 {
		return dto.Packet{}, false
	}

	// Default tshark output places an arrow between source and destination.
	if fields[3] != "→" {
		return dto.Packet{}, false
	}

	return dto.Packet{
		Number:      fields[0],
		Time:        fields[1],
		Source:      fields[2],
		Destination: fields[4],
		Protocol:    fields[5],
		Length:      fields[6],
		Info:        strings.Join(fields[7:], " "),
	}, true
}

// ParseOutput parses all valid packet summary lines from tshark output.
func ParseOutput(output string) []dto.Packet {
	var packets []dto.Packet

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
