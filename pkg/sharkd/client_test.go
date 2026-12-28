package sharkd

import (
	"bytes"
	"encoding/json/jsontext"
	"io"
	"os"
	"os/exec"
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
			Encoder:     jsontext.NewEncoder(requestBuf),
			WriteCloser: bufferWriteCloser{Buffer: requestBuf},
		},
		stdout: &jsonDecoder{
			Decoder:    jsontext.NewDecoder(stdout),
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

// TestClose checks that Close sends bye and waits for sharkd to exit.
func TestClose(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
	`)

	client, err := NewSharkdClient(t.Context())
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestCloseKillsUnresponsiveSharkd checks that Close kills sharkd when bye fails.
func TestCloseKillsUnresponsiveSharkd(t *testing.T) {
	cmd := exec.Command("sleep", "10")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}

	client := &SharkdClient{cmd: cmd}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestNewSharkdClient checks that starting sharkd initializes the client even
// when startup warnings are printed before the greeting.
func TestNewSharkdClient(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Running as user "root" and group "root". This could be dangerous.' >&2
		echo 'Hello in child.' >&2
		cat >/dev/null
	`)

	client, err := NewSharkdClient(t.Context())
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if client == nil {
		t.Fatal("NewSharkdClient() = nil, want initialized client")
	}

	if err := client.stdin.Close(); err != nil {
		t.Fatalf("close stdin: %v", err)
	}
	if err := client.cmd.Wait(); err != nil {
		t.Fatalf("wait for sharkd: %v", err)
	}
}

// TestNewSharkdClientDrainsStderr checks that large stderr output does not block sharkd.
func TestNewSharkdClientDrainsStderr(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		i=0
		while [ "$i" -lt 5000 ]; do
			echo 'sharkd diagnostic line' >&2
			i=$((i + 1))
		done
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
	`)

	client, err := NewSharkdClient(t.Context())
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestNewSharkdClientInvalidGreeting checks that a bad greeting returns an error.
func TestNewSharkdClientInvalidGreeting(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Unexpected greeting.' >&2
	`)

	client, err := NewSharkdClient(t.Context())
	if err == nil {
		t.Fatal("NewSharkdClient() error = nil, want error")
	}
	if client != nil {
		t.Fatalf("NewSharkdClient() = %#v, want nil", client)
	}
}

// TestSendResponseIDMismatch checks that a mismatched response ID returns an error.
func TestSendResponseIDMismatch(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, &bytes.Buffer{}, `
			{
				"jsonrpc": "2.0",
				"id": 2,
				"result": {
					"status": "OK"
				}
			}
		`)

	response, err := client.Load("test.pcap")
	if err == nil {
		t.Fatal("Load() error = nil, want response ID mismatch error")
	}
	if response != nil {
		t.Fatalf("Load() response = %#v, want nil", response)
	}
	if client.Filename() != "" {
		t.Fatalf("client.Filename() = %q, want empty", client.Filename())
	}
}
