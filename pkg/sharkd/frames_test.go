package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"testing"
)

// TestFrames checks that Frames sends the request and decodes the result.
func TestFrames(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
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
		`)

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

// TestFramesColumns checks that columns are sent as dynamic columnN params.
func TestFramesColumns(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": []
			}
		`)

	_, err := client.Frames(FramesParams{
		Filter: "ip",
		Columns: []FrameColumn{
			{Format: 32},
			{Format: 37},
			{Custom: "ip.addr:0"},
		},
	})
	if err != nil {
		t.Fatalf("Frames() error = %v", err)
	}

	var request struct {
		Params struct {
			Filter  string `json:"filter"`
			Column0 int    `json:"column0"`
			Column1 int    `json:"column1"`
			Column2 string `json:"column2"`
		} `json:"params"`
	}
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Params.Filter != "ip" {
		t.Fatalf("request filter = %q, want %q", request.Params.Filter, "ip")
	}
	if request.Params.Column0 != 32 || request.Params.Column1 != 37 {
		t.Fatalf("standard columns = %d, %d, want 32, 37", request.Params.Column0, request.Params.Column1)
	}
	if request.Params.Column2 != "ip.addr:0" {
		t.Fatalf("custom column = %q, want %q", request.Params.Column2, "ip.addr:0")
	}
}

// TestFramesColumnsLimit checks that too many columns are rejected when marshaling.
func TestFramesColumnsLimit(t *testing.T) {
	t.Parallel()

	params := FramesParams{Columns: make([]FrameColumn, MaxFramesColumns+1)}
	if _, err := json.Marshal(params); err == nil {
		t.Fatal("Marshal(FramesParams) error = nil, want column limit error")
	}
}
