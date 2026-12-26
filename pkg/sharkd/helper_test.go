package sharkd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bufferWriteCloser lets tests capture requests written to stdin.
type bufferWriteCloser struct {
	*bytes.Buffer
}

// Close does nothing so the buffer stays readable after the request is sent.
func (bufferWriteCloser) Close() error {
	return nil
}

// responseReader returns an io.ReadCloser that yields response.
func responseReader(response string) io.ReadCloser {
	return io.NopCloser(strings.NewReader(response))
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
