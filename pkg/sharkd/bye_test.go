package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"testing"
)

// TestBye checks that Bye sends the request and accepts an OK response.
func TestBye(t *testing.T) {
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
