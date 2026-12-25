package dto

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
