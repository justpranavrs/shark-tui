package sharkd

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"testing"
)

// TestFrame checks that Frame sends the request and decodes the protocol tree and bytes.
func TestFrame(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"tree": [
						{
							"l": "Frame 4: Packet",
							"h": [0, 170],
							"t": "proto",
							"f": "frame",
							"fn": "frame",
							"e": 10380,
							"n": [
								{
									"l": "Ethernet II",
									"fn": "eth",
									"n": [
										{
											"l": "Destination",
											"h": [0, 6],
											"f": "eth.dst == 33:33:00:00:00:16",
											"fn": "eth.dst"
										}
									]
								}
							]
						}
					],
					"bytes": "anVzdHByYW5hdnJz",
					"followers": [
						{
							"protocol": "HTTP/2",
							"filter": "http2.stream eq 1",
							"stream": 1,
							"sub_stream": 2
						}
					]
				}
			}
		`)

	response, err := client.Frame(FrameParams{Frame: 4, Proto: true, Bytes: true})
	if err != nil {
		t.Fatalf("Frame() error = %v", err)
	}
	if len(response.Result.Tree) != 1 {
		t.Fatalf("Frame() tree length = %d, want 1", len(response.Result.Tree))
	}
	if !bytes.Equal(response.Result.Bytes, []byte("justpranavrs")) {
		t.Fatalf("Frame() bytes = %q, want %q", response.Result.Bytes, "justpranavrs")
	}
	if got, want := response.Result.Followers, []Follower{{
		Protocol:  "HTTP/2",
		Filter:    "http2.stream eq 1",
		Stream:    1,
		SubStream: 2,
	}}; len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("Frame() followers = %#v, want %#v", got, want)
	}

	root := response.Result.Tree[0]
	if root.Label != "Frame 4: Packet" || root.Type != FrameTypeProtocol || root.Filter != "frame" ||
		root.FieldName != "frame" || root.Subtree != 10380 {
		t.Fatalf("Frame() root = %#v, want frame metadata", root)
	}
	if len(root.Highlight) != 2 || root.Highlight[0] != 0 || root.Highlight[1] != 170 {
		t.Fatalf("Frame() root highlight = %v, want [0 170]", root.Highlight)
	}
	if len(root.Nodes) != 1 {
		t.Fatalf("Frame() root nodes = %d, want 1", len(root.Nodes))
	}
	eth := root.Nodes[0]
	if eth.Label != "Ethernet II" || eth.FieldName != "eth" || len(eth.Nodes) != 1 {
		t.Fatalf("Frame() eth node = %#v, want Ethernet II node", eth)
	}
	dst := eth.Nodes[0]
	if dst.Label != "Destination" || dst.FieldName != "eth.dst" || dst.Filter != "eth.dst == 33:33:00:00:00:16" {
		t.Fatalf("Frame() destination node = %#v, want eth.dst", dst)
	}

	var request FrameRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodFrame {
		t.Fatalf("request method = %q, want %q", request.Method, MethodFrame)
	}
	if request.Params.Frame != 4 || !request.Params.Proto || !request.Params.Bytes {
		t.Fatalf("request params = %#v, want frame 4, proto true, and bytes true", request.Params)
	}
}

// TestFrameBatch checks that FrameBatch streams requests for the given frames and matches responses by ID.
func TestFrameBatch(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 3,
				"result": {
					"tree": [
						{"l": "Frame 6"}
					]
				}
			}
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"tree": [
						{"l": "Frame 4"}
					]
				}
			}
			{
				"jsonrpc": "2.0",
				"id": 2,
				"result": {
					"tree": [
						{"l": "Frame 5"}
					]
				}
			}
		`)

	responses, err := client.FrameBatch(FrameBatchParams{
		Frames: []int{4, 5, 6},
		Proto:  true,
		Bytes:  true,
	})
	if err != nil {
		t.Fatalf("FrameBatch() error = %v", err)
	}
	if len(responses) != 3 {
		t.Fatalf("FrameBatch() response count = %d, want 3", len(responses))
	}
	for i, want := range []string{"Frame 4", "Frame 5", "Frame 6"} {
		if got := responses[i].Result.Tree[0].Label; got != want {
			t.Fatalf("FrameBatch() response %d label = %q, want %q", i, got, want)
		}
	}

	decoder := jsontext.NewDecoder(bytes.NewReader(requestBuf.Bytes()))
	for i, wantFrame := range []int{4, 5, 6} {
		var request FrameRequest
		if err := json.UnmarshalDecode(decoder, &request); err != nil {
			t.Fatalf("decode request %d: %v", i, err)
		}
		if request.ID != i+1 {
			t.Fatalf("request %d id = %d, want %d", i, request.ID, i+1)
		}
		if request.Method != MethodFrame {
			t.Fatalf("request %d method = %q, want %q", i, request.Method, MethodFrame)
		}
		if request.Params.Frame != wantFrame || !request.Params.Proto || !request.Params.Bytes {
			t.Fatalf("request %d params = %#v, want frame %d, proto true, and bytes true", i, request.Params, wantFrame)
		}
	}
}

// TestFrameBatchEmptyFrames checks that an empty frame list sends no requests.
func TestFrameBatchEmptyFrames(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, "")

	responses, err := client.FrameBatch(FrameBatchParams{Frames: []int{}})
	if err != nil {
		t.Fatalf("FrameBatch() error = %v", err)
	}
	if len(responses) != 0 {
		t.Fatalf("FrameBatch() response count = %d, want 0", len(responses))
	}
	if requestBuf.Len() != 0 {
		t.Fatalf("FrameBatch() wrote %d request bytes, want 0", requestBuf.Len())
	}
}

// TestFrameBatchRPCError checks that an RPC error still drains remaining responses.
func TestFrameBatchRPCError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, &bytes.Buffer{}, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -2001,
					"message": "Frame not found"
				}
			}
			{
				"jsonrpc": "2.0",
				"id": 2,
				"result": {
					"tree": [
						{"l": "Frame 5"}
					]
				}
			}
		`)

	responses, err := client.FrameBatch(FrameBatchParams{
		Frames: []int{4, 5},
		Proto:  true,
	})
	if err == nil {
		t.Fatal("FrameBatch() error = nil, want error")
	}
	if len(responses) != 2 {
		t.Fatalf("FrameBatch() response count = %d, want 2", len(responses))
	}
	if responses[0] == nil || responses[0].Error == nil {
		t.Fatalf("FrameBatch() first response = %#v, want error response", responses[0])
	}
	if responses[1] == nil || len(responses[1].Result.Tree) != 1 {
		t.Fatalf("FrameBatch() second response = %#v, want tree response", responses[1])
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("FrameBatch() error = %T, want *Error", err)
	}
}
