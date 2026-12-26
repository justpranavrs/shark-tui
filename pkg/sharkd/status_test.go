package sharkd

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestStatus checks that Status sends the request and decodes the result.
func TestStatus(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &requestBuf},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"frames": 15483,
					"duration": 121.416735000,
					"filename": "noisy_traffic.pcap",
					"filesize": 20761743,
					"columns": ["No.", "Time", "Source", "Destination", "Protocol", "Length", "Info"],
					"column_info": [
						{"title": "No.", "format": "%m", "visible": true, "display": "R"},
						{"title": "Time", "format": "%t", "visible": true, "display": "R"},
						{"title": "Source", "format": "%s", "visible": true, "display": "R"},
						{"title": "Destination", "format": "%d", "visible": true, "display": "R"},
						{"title": "Protocol", "format": "%p", "visible": true, "display": "R"},
						{"title": "Length", "format": "%L", "visible": true, "display": "R"},
						{"title": "Info", "format": "%i", "visible": true, "display": "R"}
					]
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if response.Result.Frames != 15483 {
		t.Fatalf("Status() frames = %d, want %d", response.Result.Frames, 15483)
	}
	if response.Result.Duration != 121.416735 {
		t.Fatalf("Status() duration = %f, want %f", response.Result.Duration, 121.416735)
	}
	if response.Result.Filename != "noisy_traffic.pcap" {
		t.Fatalf("Status() filename = %q, want %q", response.Result.Filename, "noisy_traffic.pcap")
	}
	if response.Result.Filesize != 20761743 {
		t.Fatalf("Status() filesize = %d, want %d", response.Result.Filesize, 20761743)
	}
	if len(response.Result.Columns) != 7 {
		t.Fatalf("Status() columns = %d, want 7", len(response.Result.Columns))
	}
	if len(response.Result.ColumnInfo) != 7 {
		t.Fatalf("Status() column_info = %d, want 7", len(response.Result.ColumnInfo))
	}
	if response.Result.ColumnInfo[0] != (ColumnInfo{Title: "No.", Format: "%m", Visible: true, Display: DisplayTypeStrings}) {
		t.Fatalf("Status() column_info[0] = %#v, want first column info", response.Result.ColumnInfo[0])
	}
	if len(client.Columns()) != 7 || client.Columns()[0] != "No." {
		t.Fatalf("client.Columns() = %v, want 7 column headers beginning with %q", client.Columns(), "No.")
	}

	var request StatusRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodStatus {
		t.Fatalf("request method = %q, want %q", request.Method, MethodStatus)
	}
}
