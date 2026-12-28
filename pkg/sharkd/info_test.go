package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"testing"
)

// TestInfo checks that Info sends the request and decodes column formats.
func TestInfo(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"columns": [
						{"name": "Number", "format": "%m"},
						{"name": "Source address", "format": "%s"},
						{"name": "Information", "format": "%i"}
					],
					"stats": []
				}
			}
		`)

	response, err := client.Info()
	if err != nil {
		t.Fatalf("Info() error = %v", err)
	}
	if len(response.Result.Columns) != 3 {
		t.Fatalf("Info() columns length = %d, want 3", len(response.Result.Columns))
	}
	want := InfoColumn{Name: "Number", Format: "%m"}
	if response.Result.Columns[0] != want {
		t.Fatalf("Info() columns[0] = %#v, want %#v", response.Result.Columns[0], want)
	}

	var request InfoRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodInfo {
		t.Fatalf("request method = %q, want %q", request.Method, MethodInfo)
	}
}
