package dto

import "github.com/justpranavrs/shark-tui/pkg/sharkd"

// PacketInfo holds the summary column values shown in the packet list.
type PacketInfo = []string

// Packet holds all parsed data for one packet: its column values, verbose
// details, and raw bytes dump.
type Packet struct {
	Info    PacketInfo
	Details []sharkd.FrameTreeNode
	Bytes   []byte
}
