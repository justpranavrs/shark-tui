package dto

import "github.com/justpranavrs/shark-tui/pkg/sharkd"

// PacketInfo holds the summary fields shown in the packet list.
type PacketInfo struct {
	Number      string
	Time        string
	Source      string
	Destination string
	Protocol    string
	Length      string
	Info        string
}

// Packet holds all parsed data for one packet: its summary info, verbose
// details, and raw bytes dump.
type Packet struct {
	Info    PacketInfo
	Details []sharkd.FrameTreeNode
	Bytes   string
}
