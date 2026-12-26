package sharkd

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestFrames checks that Frames sends the request and decodes the result.
func TestFrames(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &requestBuf},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": [
					{
						"c": ["3", "0.185438", "255.255.255.255", "ff02::1", "ICMPv6", "110", "Router Advertisement"],
						"num": 3,
						"bg": "fce0ff",
						"fg": "12272e"
					},
					{
						"c": ["4", "0.189285", "192.0.2.10", "ff02::1", "ICMPv6", "170", "Multicast Listener Report Message v2"],
						"num": 4,
						"bg": "fce0ff",
						"fg": "12272e"
					},
					{
						"c": ["6", "0.229739", "198.51.100.20", "203.0.113.30", "TLSv1.2", "167", "Application Data"],
						"num": 6,
						"bg": "e7e6ff",
						"fg": "12272e"
					}
				]
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Frames(FramesParams{Filter: "ipv6", Skip: 1, Limit: 2, Refs: "1"})
	if err != nil {
		t.Fatalf("Frames() error = %v", err)
	}
	if len(response.Result) != 3 {
		t.Fatalf("Frames() result length = %d, want 3", len(response.Result))
	}
	if response.Result[0].Num != 3 {
		t.Fatalf("Frames() first frame number = %d, want 3", response.Result[0].Num)
	}
	if len(response.Result[0].Columns) != 7 {
		t.Fatalf("Frames() first frame columns = %d, want 7", len(response.Result[0].Columns))
	}
	if response.Result[0].BG != "fce0ff" || response.Result[0].FG != "12272e" {
		t.Fatalf("Frames() first frame colors = %q, %q, want %q, %q", response.Result[0].BG, response.Result[0].FG, "fce0ff", "12272e")
	}

	var request FramesRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodFrames {
		t.Fatalf("request method = %q, want %q", request.Method, MethodFrames)
	}
	if request.Params.Filter != "ipv6" || request.Params.Skip != 1 || request.Params.Limit != 2 || request.Params.Refs != "1" {
		t.Fatalf("request params = %#v, want filter, skip, limit, and refs", request.Params)
	}
}
