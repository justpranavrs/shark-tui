package dto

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
	Details string
	Bytes   string
}

// Headers holds the table column headers matching PacketInfo's fields.
var Headers = []string{"No.", "Time", "Source", "Destination", "Protocol", "Length", "Info"}
