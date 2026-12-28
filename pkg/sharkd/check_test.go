package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"testing"
)

// TestCheck checks that Check sends the request and accepts an OK response.
func TestCheck(t *testing.T) {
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

	response, err := client.Check(CheckParams{Filter: "tcp.dstport == 80"})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if response.Result.Status != "OK" {
		t.Fatalf("Check() status = %q, want %q", response.Result.Status, "OK")
	}

	var request CheckRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodCheck {
		t.Fatalf("request method = %q, want %q", request.Method, MethodCheck)
	}
	if request.Params.Filter != "tcp.dstport == 80" {
		t.Fatalf("request filter = %q, want %q", request.Params.Filter, "tcp.dstport == 80")
	}
}
