package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"errors"
	"testing"
)

// TestLoad checks that Load sends the request and accepts an OK response.
func TestLoad(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"status": "OK"
				}
			}
		`)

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

// TestLoadError checks that sharkd RPC errors are returned as *Error.
func TestLoadError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		response string
		file     string
		code     ErrorCode
		message  string
	}{
		{
			name: "invalid params",
			response: `{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -32602,
					"message": "Invalid params"
				}
			}`,
			file:    "bad.pcap",
			code:    ErrorCodeInvalidParams,
			message: "Invalid params",
		},
		{
			name: "rpc error",
			response: `{
				"jsonrpc": "2.0",
				"id": 1,
				"error": {
					"code": -2001,
					"message": "Unable to open the file"
				}
			}`,
			file:    "missing.pcap",
			code:    ErrorCode(-2001),
			message: "Unable to open the file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t, &bytes.Buffer{}, tt.response)
			response, err := client.Load(tt.file)
			if err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if response == nil || response.Error == nil {
				t.Fatalf("Load() response = %#v, want response with error", response)
			}
			if response.Error.Code != tt.code {
				t.Fatalf("error code = %d, want %d", response.Error.Code, tt.code)
			}
			if response.Error.Message != tt.message {
				t.Fatalf("error message = %q, want %q", response.Error.Message, tt.message)
			}
			if _, ok := errors.AsType[*Error](err); !ok {
				t.Fatalf("Load() error = %T, want *Error", err)
			}
		})
	}
}
