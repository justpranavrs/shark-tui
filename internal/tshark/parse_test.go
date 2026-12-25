package tshark

import (
	"testing"

	"github.com/justpranavrs/shark-tui/internal/dto"
)

func TestParseLine(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		line string
		want dto.PacketInfo
		ok   bool
	}{
		{
			name: "full line",
			line: "    1 0.000000000 fe80::1 → ff02::1 ICMPv6 110 Router Advertisement from aa:bb:cc:dd:ee:ff",
			want: dto.PacketInfo{
				Number:      "1",
				Time:        "0.000000000",
				Source:      "fe80::1",
				Destination: "ff02::1",
				Protocol:    "ICMPv6",
				Length:      "110",
				Info:        "Router Advertisement from aa:bb:cc:dd:ee:ff",
			},
			ok: true,
		},
		{
			name: "exactly seven fields",
			line: "2 0.002712505 192.0.2.1 → 198.51.100.1 TCP 66",
			want: dto.PacketInfo{
				Number:      "2",
				Time:        "0.002712505",
				Source:      "192.0.2.1",
				Destination: "198.51.100.1",
				Protocol:    "TCP",
				Length:      "66",
				Info:        "",
			},
			ok: true,
		},
		{
			name: "whitespace separated fields",
			line: "\t3\t0.003\t10.0.0.1\t→\t10.0.0.2\tUDP\t42\tdata",
			want: dto.PacketInfo{
				Number:      "3",
				Time:        "0.003",
				Source:      "10.0.0.1",
				Destination: "10.0.0.2",
				Protocol:    "UDP",
				Length:      "42",
				Info:        "data",
			},
			ok: true,
		},
		{
			name: "missing arrow",
			line: "1 0.0 192.0.2.1 198.51.100.1 TCP 60 data",
			ok:   false,
		},
		{
			name: "too few fields",
			line: "1 0.0 192.0.2.1 → 198.51.100.1 TCP",
			ok:   false,
		},
		{
			name: "empty line",
			line: "",
			ok:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, ok := ParseLine(test.line)
			if ok != test.ok {
				t.Fatalf("ParseLine(%q) ok = %v, want %v", test.line, ok, test.ok)
			}
			if ok && got != test.want {
				t.Fatalf("ParseLine(%q) = %+v, want %+v", test.line, got, test.want)
			}
		})
	}
}

func TestParseOutput(t *testing.T) {
	t.Parallel()

	output := "    1 0.000000000 fe80::1 → ff02::1 ICMPv6 110 Router Advertisement\n" +
		"\n" +
		"not a packet line\n" +
		"2 0.002712505 192.0.2.1 → 198.51.100.1 TCP 66 12345 → 80 [SYN]\n"

	packets := ParseOutput(output)
	if len(packets) != 2 {
		t.Fatalf("ParseOutput() returned %d packets, want 2", len(packets))
	}
	if packets[0].Number != "1" || packets[0].Info != "Router Advertisement" {
		t.Fatalf("ParseOutput()[0] = %+v, want first packet", packets[0])
	}
	if packets[1].Number != "2" || packets[1].Info != "12345 → 80 [SYN]" {
		t.Fatalf("ParseOutput()[1] = %+v, want second packet", packets[1])
	}
}

func TestParseDetails(t *testing.T) {
	t.Parallel()

	output := "leading noise\n" +
		"Frame 1: Packet, 46 bytes on wire\n" +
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

func TestParseDetailsNoFrames(t *testing.T) {
	t.Parallel()

	if details := ParseDetails("no frame here\nstill no frame\n"); len(details) != 0 {
		t.Fatalf("ParseDetails() returned %d blocks, want 0", len(details))
	}
}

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

func TestParseBytesEmpty(t *testing.T) {
	t.Parallel()

	if bytes := ParseBytes(""); len(bytes) != 0 {
		t.Fatalf("ParseBytes() returned %d blocks, want 0", len(bytes))
	}
	if bytes := ParseBytes("\n\n"); len(bytes) != 0 {
		t.Fatalf("ParseBytes() returned %d blocks, want 0", len(bytes))
	}
}
