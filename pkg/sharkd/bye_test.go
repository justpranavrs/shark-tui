package sharkd

import (
	"bytes"
	"encoding/json"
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
