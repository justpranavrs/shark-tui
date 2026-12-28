package sharkd

import (
	"bytes"
	json "encoding/json/v2"
	"testing"
)

// TestComplete checks that Complete sends the request and decodes the matching fields.
func TestComplete(t *testing.T) {
	t.Parallel()

	var requestBuf bytes.Buffer
	client := newTestClient(t, &requestBuf, `
			{
				"jsonrpc": "2.0",
				"id": 1,
				"result": {
					"field": [
						{"f": "http.request.method", "t": 26, "n": "Request Method"},
						{"f": "http.request.uri", "t": 26, "n": "Request URI"}
					]
				}
			}
		`)

	response, err := client.Complete(CompleteParams{Field: "http.request"})
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if len(response.Result.Field) != 2 {
		t.Fatalf("Complete() field length = %d, want 2", len(response.Result.Field))
	}
	want := CompleteField{
		FieldReference: "http.request.method",
		FieldType:      26,
		FieldName:      "Request Method",
	}
	if response.Result.Field[0] != want {
		t.Fatalf("Complete() field[0] = %#v, want %#v", response.Result.Field[0], want)
	}

	var request CompleteRequest
	if err := json.Unmarshal(requestBuf.Bytes(), &request); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if request.Method != MethodComplete {
		t.Fatalf("request method = %q, want %q", request.Method, MethodComplete)
	}
	if request.Params.Field != "http.request" {
		t.Fatalf("request field = %q, want %q", request.Params.Field, "http.request")
	}
}
