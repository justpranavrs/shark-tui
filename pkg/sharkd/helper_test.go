package sharkd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newTestClient returns a client backed by requestBuf and response.
func newTestClient(t *testing.T, requestBuf *bytes.Buffer, response string) *SharkdClient {
	t.Helper()

	stdout := strings.NewReader(response)

	return &SharkdClient{
		stdin: &jsonEncoder{
			Encoder:     json.NewEncoder(requestBuf),
			WriteCloser: bufferWriteCloser{Buffer: requestBuf},
		},
		stdout: &jsonDecoder{
			Decoder:    json.NewDecoder(stdout),
			ReadCloser: io.NopCloser(stdout),
		},
		jsonRPCVersion: "2.0",
	}
}

// bufferWriteCloser lets tests capture requests written to stdin.
type bufferWriteCloser struct {
	*bytes.Buffer
}

// Close does nothing so the buffer stays readable after the request is sent.
func (bufferWriteCloser) Close() error {
	return nil
}

// writeFakeSharkd puts a script named sharkd first in PATH.
func writeFakeSharkd(t *testing.T, script string) {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(script), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimLeft(line, "\t")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sharkd")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+strings.Join(lines, "\n")+"\n"), 0o755); err != nil {
		t.Fatalf("write fake sharkd: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
