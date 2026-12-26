package sharkd

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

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
