package tshark

import (
	"testing"

	"github.com/justpranavrs/shark-tui/internal/dto"
)

// TestParseLine verifies that a default tshark packet summary line is split
// into the expected packet fields.
func TestParseLine(t *testing.T) {
	t.Parallel()

	// Parse a realistic line with leading spaces and the Unicode arrow.
	packet, ok := ParseLine("    1 0.000000000 fe80::1 → ff02::1 ICMPv6 110 Router Advertisement from aa:bb:cc:dd:ee:ff")
	if !ok {
		t.Fatal("ParseLine returned false for valid tshark output")
	}

	// Verify every parsed column matches the input line.
	want := dto.PacketInfo{
		Number:      "1",
		Time:        "0.000000000",
		Source:      "fe80::1",
		Destination: "ff02::1",
		Protocol:    "ICMPv6",
		Length:      "110",
		Info:        "Router Advertisement from aa:bb:cc:dd:ee:ff",
	}

	if packet != want {
		t.Fatalf("ParseLine() = %+v, want %+v", packet, want)
	}
}

// TestParseLineInvalid verifies that lines without the expected tshark packet
// summary structure are rejected.
func TestParseLineInvalid(t *testing.T) {
	t.Parallel()

	// Invalid inputs include empty lines, arbitrary text, and a line missing
	// the arrow between source and destination.
	for _, line := range []string{"", "not a tshark line", "1 0.0 192.0.2.1 198.51.100.1 TCP 60 data"} {
		if _, ok := ParseLine(line); ok {
			t.Fatalf("ParseLine(%q) returned true, want false", line)
		}
	}
}

// TestParseOutput verifies that ParseOutput keeps valid packet lines and skips
// blank lines.
func TestParseOutput(t *testing.T) {
	t.Parallel()

	// Include a blank line between packets to ensure it is ignored.
	output := "    1 0.000000000 fe80::1 → ff02::1 ICMPv6 110 Router Advertisement\n" +
		"\n" +
		"2 0.002712505 192.0.2.1 → 198.51.100.1 TCP 66 12345 → 80 [SYN]\n"

	packets := ParseOutput(output)
	if len(packets) != 2 {
		t.Fatalf("ParseOutput() returned %d packets, want 2", len(packets))
	}
}

// TestParseDetails verifies that verbose tshark output is split into one block
// per packet using frame headers.
func TestParseDetails(t *testing.T) {
	t.Parallel()

	output := "Frame 1: Packet, 46 bytes on wire\n" +
		"    Ethernet II, Src: aa:bb\n" +
		"\n" +
		"Frame 2: Packet, 60 bytes on wire\n" +
		"    Internet Protocol Version 4\n" +
		"        Source Address: 10.0.0.1\n" +
		"\n"

	details := ParseDetails(output)
	if len(details) != 2 {
		t.Fatalf("ParseDetails() returned %d blocks, want 2", len(details))
	}

	wantFirst := "Frame 1: Packet, 46 bytes on wire\n    Ethernet II, Src: aa:bb"
	if details[0] != wantFirst {
		t.Fatalf("ParseDetails()[0] = %q, want %q", details[0], wantFirst)
	}

	wantSecond := "Frame 2: Packet, 60 bytes on wire\n    Internet Protocol Version 4\n        Source Address: 10.0.0.1"
	if details[1] != wantSecond {
		t.Fatalf("ParseDetails()[1] = %q, want %q", details[1], wantSecond)
	}
}

// TestParseBytes verifies that hex dump output is split into one block per
// packet and that blank lines are ignored.
func TestParseBytes(t *testing.T) {
	t.Parallel()

	output := "0000  00 11 22 33\n" +
		"0010  44 55 66 77\n" +
		"\n" +
		"0000  aa bb cc dd\n" +
		"\n"

	bytes := ParseBytes(output)
	if len(bytes) != 2 {
		t.Fatalf("ParseBytes() returned %d blocks, want 2", len(bytes))
	}

	wantFirst := "0000  00 11 22 33\n0010  44 55 66 77"
	if bytes[0] != wantFirst {
		t.Fatalf("ParseBytes()[0] = %q, want %q", bytes[0], wantFirst)
	}

	wantSecond := "0000  aa bb cc dd"
	if bytes[1] != wantSecond {
		t.Fatalf("ParseBytes()[1] = %q, want %q", bytes[1], wantSecond)
	}
}
