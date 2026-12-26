package sharkd

import (
	"bytes"
	"os/exec"
	"testing"
)

// TestClose checks that Close sends bye and waits for sharkd to exit.
func TestClose(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		read -r _
		echo '{"jsonrpc":"2.0","id":1,"result":{"status":"OK"}}'
	`)

	client, err := NewSharkdClient()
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

// TestNewSharkdClient checks that starting sharkd initializes the client.
func TestNewSharkdClient(t *testing.T) {
	writeFakeSharkd(t, `
		echo 'Hello in child.' >&2
		cat >/dev/null
	`)

	client, err := NewSharkdClient()
	if err != nil {
		t.Fatalf("NewSharkdClient() error = %v", err)
	}
	if client.cmd == nil || client.stdin == nil || client.stdout == nil {
		t.Fatalf("NewSharkdClient() = %#v, want initialized client", client)
	}
	if client.jsonRPCVersion != "2.0" {
		t.Fatalf("jsonRPCVersion = %q, want %q", client.jsonRPCVersion, "2.0")
	}
	if client.lastID != 0 {
		t.Fatalf("lastID = %d, want 0", client.lastID)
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

	client, err := NewSharkdClient()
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
		cat >/dev/null
	`)

	client, err := NewSharkdClient()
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

	client := &SharkdClient{
		stdin: bufferWriteCloser{Buffer: &bytes.Buffer{}},
		stdout: responseReader(`
			{
				"jsonrpc": "2.0",
				"id": 2,
				"result": {
					"status": "OK"
				}
			}
		`),
		jsonRPCVersion: "2.0",
	}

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
