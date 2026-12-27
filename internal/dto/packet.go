package dto

import "github.com/justpranavrs/tfin/pkg/sharkd"

// Packet holds all parsed data for one packet: its column values, verbose
// details, raw bytes dump, and followable streams.
type Packet struct {
	Info      sharkd.Frame
	Details   []sharkd.FrameTreeNode
	Bytes     []byte
	Followers []sharkd.Follower
}
