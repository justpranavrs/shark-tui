package sharkd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"testing"
)

// TestBye checks that Bye sends the request and accepts an OK response.
func TestBye(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &requestBuf},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"status": "OK"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Bye()
	if err != nil {
		t.Fatalf("Bye() error = %v", err)
	}
	if response.Result.Status != "OK" {
		t.Fatalf("Bye() status = %q, want %q", response.Result.Status, "OK")
	}

	var request ByeRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodBye {
		t.Fatalf("request method = %q, want %q", request.Method, MethodBye)
	}
}

// TestClose checks that Close sends bye and waits for sharkd to exit.
func TestClose(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
	`)

	client, err := NewSharkdClient()
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestCloseKillsUnresponsiveSharkd checks that Close kills sharkd when bye fails.
func TestCloseKillsUnresponsiveSharkd(t *testing.T) {
	cmd := exec.Command("sleep", "10")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}

	client := &SharkdClient{cmd: cmd}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestFrame checks that Frame sends the request and decodes the protocol tree.
func TestFrame(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &requestBuf},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"tree": [
						{
							"l": "Frame 4: Packet, 170 bytes on wire (1360 bits), 170 bytes captured (1360 bits)",
							"h": [0, 170],
							"t": "proto",
							"f": "frame",
							"fn": "frame",
							"e": 10380,
							"n": [
								{
									"l": "Ethernet II",
									"h": [0, 14],
									"t": "proto",
									"f": "eth",
									"fn": "eth",
									"e": 8472,
									"n": [
										{
											"l": "Destination: IPv6mcast_16 (33:33:00:00:00:16)",
											"h": [0, 6],
											"f": "eth.dst == 33:33:00:00:00:16",
											"fn": "eth.dst",
											"e": 8474,
											"n": [
												{
													"l": "IG bit: Group address (multicast/broadcast)",
													"h": [0, 3],
													"f": "eth.dst.ig == True",
													"fn": "eth.dst.ig"
												}
											]
										}
									]
								}
							]
						}
					]
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Frame(FrameParams{Frame: 4, Proto: true})
	if err != nil {
		t.Fatalf("Frame() error = %v", err)
	}
	if len(response.Result.Tree) != 1 {
		t.Fatalf("Frame() tree length = %d, want 1", len(response.Result.Tree))
	}

	root := response.Result.Tree[0]
	if root.Label != "Frame 4: Packet, 170 bytes on wire (1360 bits), 170 bytes captured (1360 bits)" {
		t.Fatalf("Frame() root label = %q", root.Label)
	}
	if len(root.Highlight) != 2 || root.Highlight[0] != 0 || root.Highlight[1] != 170 {
		t.Fatalf("Frame() root highlight = %v, want [0 170]", root.Highlight)
	}
	if root.Type != "proto" || root.Filter != "frame" || root.FieldName != "frame" || root.Subtree != 10380 {
		t.Fatalf("Frame() root = %#v, want proto metadata", root)
	}
	if len(root.Nodes) != 1 {
		t.Fatalf("Frame() root nodes = %d, want 1", len(root.Nodes))
	}

	eth := root.Nodes[0]
	if eth.Label != "Ethernet II" || eth.Type != "proto" || len(eth.Nodes) != 1 {
		t.Fatalf("Frame() eth node = %#v, want Ethernet II protocol node", eth)
	}
	dst := eth.Nodes[0]
	if dst.Label != "Destination: IPv6mcast_16 (33:33:00:00:00:16)" || dst.FieldName != "eth.dst" {
		t.Fatalf("Frame() destination node = %#v, want eth.dst", dst)
	}
	if len(dst.Nodes) != 1 || dst.Nodes[0].FieldName != "eth.dst.ig" {
		t.Fatalf("Frame() destination children = %#v, want eth.dst.ig", dst.Nodes)
	}

	var request FrameRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodFrame {
		t.Fatalf("request method = %q, want %q", request.Method, MethodFrame)
	}
	if request.Params.Frame != 4 || !request.Params.Proto {
		t.Fatalf("request params = %#v, want frame 4 and proto true", request.Params)
	}
}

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

// TestLoad checks that Load sends the request and accepts an OK response.
func TestLoad(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &requestBuf},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"status": "OK"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Load("test.pcap")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if response.Result.Status != "OK" {
		t.Fatalf("Load() status = %q, want %q", response.Result.Status, "OK")
	}
	if client.Filename() != "test.pcap" {
		t.Fatalf("client.Filename() = %q, want %q", client.Filename(), "test.pcap")
	}

	var request LoadRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.JSONRPC != "2.0" {
		t.Fatalf("request jsonrpc = %q, want %q", request.JSONRPC, "2.0")
	}
	if request.ID != 1 {
		t.Fatalf("request id = %d, want 1", request.ID)
	}
	if request.Method != MethodLoad {
		t.Fatalf("request method = %q, want %q", request.Method, MethodLoad)
	}
	if request.Params.File != "test.pcap" {
		t.Fatalf("request file = %q, want %q", request.Params.File, "test.pcap")
	}
}

// TestLoadInvalidParams checks that an invalid params error is returned.
func TestLoadInvalidParams(t *testing.T) {
	t.Parallel()

	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &bytes.Buffer{}},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -32602,
					"message": "Invalid params"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Load("bad.pcap")
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if response == nil || response.Error == nil {
		t.Fatalf("Load() response = %#v, want response with error", response)
	}
	if response.Error.Code != ErrorCodeInvalidParams {
		t.Fatalf("error code = %d, want %d", response.Error.Code, ErrorCodeInvalidParams)
	}
	if response.Error.Message != "Invalid params" {
		t.Fatalf("error message = %q, want %q", response.Error.Message, "Invalid params")
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("Load() error = %T, want *Error", err)
	}
}

// TestLoadRPCError checks that a sharkd RPC error is returned as an *Error.
func TestLoadRPCError(t *testing.T) {
	t.Parallel()

	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &bytes.Buffer{}},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -2001,
					"message": "Unable to open the file"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Load("missing.pcap")
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if response == nil || response.Error == nil {
		t.Fatalf("Load() response = %#v, want response with error", response)
	}
	if response.Error.Code != ErrorCode(-2001) {
		t.Fatalf("error code = %d, want -2001", response.Error.Code)
	}
	if response.Error.Message != "Unable to open the file" {
		t.Fatalf("error message = %q, want %q", response.Error.Message, "Unable to open the file")
	}

	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("Load() error = %T, want *Error", err)
	}
}

// TestNewSharkdClient checks that starting sharkd initializes the client.
func TestNewSharkdClient(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		cat >/dev/null
	`)

	client, err := NewSharkdClient()
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if client.cmd == nil || client.stdin == nil || client.stdout == nil {
		t.Fatalf("NewSharkdClient() = %#v, want initialized client", client)
	}
	if client.jsonRPCVersion != "2.0" {
		t.Fatalf("jsonRPCVersion = %q, want %q", client.jsonRPCVersion, "2.0")
	}
	if client.lastID != 0 {
		t.Fatalf("lastID = %d, want 0", client.lastID)
	}

	if err := client.stdin.Close(); err != nil {
		t.Fatalf("close stdin: %v", err)
	}
	if err := client.cmd.Wait(); err != nil {
		t.Fatalf("wait for sharkd: %v", err)
	}
}

// TestNewSharkdClientDrainsStderr checks that large stderr output does not block sharkd.
func TestNewSharkdClientDrainsStderr(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		i=0
		while [ "$i" -lt 5000 ]; do
			echo 'sharkd diagnostic line' >&2
			i=$((i + 1))
		done
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
	`)

	client, err := NewSharkdClient()
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestNewSharkdClientInvalidGreeting checks that a bad greeting returns an error.
func TestNewSharkdClientInvalidGreeting(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Unexpected greeting.' >&2
		cat >/dev/null
	`)

	client, err := NewSharkdClient()
	if err == nil {
		t.Fatal("NewSharkdClient() error = nil, want error")
	}
	if client != nil {
		t.Fatalf("NewSharkdClient() = %#v, want nil", client)
	}
}

// TestSendResponseIDMismatch checks that a mismatched response ID returns an error.
func TestSendResponseIDMismatch(t *testing.T) {
	t.Parallel()

	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &bytes.Buffer{}},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 2,
				"result": {
					"status": "OK"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

	response, err := client.Load("test.pcap")
	if err == nil {
		t.Fatal("Load() error = nil, want response ID mismatch error")
	}
	if response != nil {
		t.Fatalf("Load() response = %#v, want nil", response)
	}
	if client.Filename() != "" {
		t.Fatalf("client.Filename() = %q, want empty", client.Filename())
	}
}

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
