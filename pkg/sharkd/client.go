package sharkd

import (
	"bufio"
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// SharkdGreeting is the message sharkd writes to stderr when it starts.
const SharkdGreeting = "Hello in child."

// Metadata holds information about the loaded capture file.
type Metadata struct {
	// Filename is the path of the loaded capture file.
	Filename string
	// Columns are the packet list column headers.
	Columns []string
}

// jsonEncoder wraps a jsontext.Encoder with the underlying pipe's Close method
// so the client can close stdin on stream errors.
type jsonEncoder struct {
	*jsontext.Encoder
	io.WriteCloser
}

// Encode marshals v and writes it as a JSON value to the stream.
func (e *jsonEncoder) Encode(v any) error {
	return json.MarshalEncode(e.Encoder, v)
}

// jsonDecoder wraps a jsontext.Decoder with the underlying pipe's Close method.
type jsonDecoder struct {
	*jsontext.Decoder
	io.ReadCloser
}

// Decode reads the next JSON value from the stream and unmarshals it into v.
func (d *jsonDecoder) Decode(v any) error {
	return json.UnmarshalDecode(d.Decoder, v)
}

// SharkdClient manages a sharkd process and its JSON-RPC communication.
type SharkdClient struct {
	// mu serializes requests to sharkd.
	mu sync.Mutex
	// cmd is the running sharkd process.
	cmd *exec.Cmd
	// stdin encodes JSON-RPC requests written to sharkd.
	stdin *jsonEncoder
	// stdout decodes JSON-RPC responses read from sharkd.
	stdout *jsonDecoder
	// jsonRPCVersion is the JSON-RPC protocol version sent with requests.
	jsonRPCVersion string
	// lastID is the identifier of the most recently sent request.
	lastID int
	// metadata holds cached information about the loaded capture file.
	metadata Metadata
}

// NewSharkdClient starts a sharkd process tied to ctx and verifies its greeting.
func NewSharkdClient(ctx context.Context) (*SharkdClient, error) {
	cmd := exec.CommandContext(ctx, "sharkd", "-")

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("create sharkd stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, fmt.Errorf("create sharkd stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		return nil, fmt.Errorf("create sharkd stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		_ = stderr.Close()
		return nil, fmt.Errorf("start sharkd: %w", err)
	}

	// sharkd writes its greeting to stderr, possibly preceded by startup
	// warnings such as running as root. Read lines until the greeting confirms
	// the process started before sending any JSON-RPC requests.
	stderrReader := bufio.NewReader(stderr)
	for {
		line, err := stderrReader.ReadString('\n')
		if err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return nil, fmt.Errorf("read sharkd greeting: %w", err)
		}
		if strings.TrimSpace(line) == SharkdGreeting {
			break
		}
	}

	// TODO: Forward sharkd stderr to a logger instead of discarding it.
	go func() {
		_, _ = io.Copy(io.Discard, stderrReader)
	}()

	return &SharkdClient{
		cmd: cmd,
		stdin: &jsonEncoder{
			Encoder:     jsontext.NewEncoder(stdin),
			WriteCloser: stdin,
		},
		stdout: &jsonDecoder{
			Decoder:    jsontext.NewDecoder(stdout),
			ReadCloser: stdout,
		},
		jsonRPCVersion: "2.0",
		lastID:         0,
	}, nil
}

// Close ends the sharkd session gracefully with bye, falling back to killing
// the process if that fails.
func (c *SharkdClient) Close() error {
	if c.cmd == nil || c.cmd.Process == nil {
		return nil
	}

	if _, err := c.Bye(); err == nil {
		if err := c.cmd.Wait(); err != nil {
			return fmt.Errorf("wait for sharkd: %w", err)
		}

		return nil
	}

	if err := c.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		_ = c.cmd.Wait()
		return fmt.Errorf("kill sharkd: %w", err)
	}
	_ = c.cmd.Wait()

	return nil
}

// Columns returns the packet list column headers.
func (c *SharkdClient) Columns() []string {
	return c.metadata.Columns
}

// Filename returns the path of the loaded capture file.
func (c *SharkdClient) Filename() string {
	return c.metadata.Filename
}

// send writes a JSON-RPC request to sharkd and decodes the response into
// response, checking that the response matches the request ID.
func (c *SharkdClient) send[R any](method Method, params any, response *Response[R]) error {
	if c.stdin == nil || c.stdout == nil {
		return errors.New("sharkd client is not running")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.lastID++
	request := Request[any]{
		JSONRPC: c.jsonRPCVersion,
		ID:      c.lastID,
		Method:  method,
		Params:  params,
	}

	if err := c.stdin.Encode(request); err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	if err := c.stdout.Decode(response); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if response.ID != request.ID {
		return fmt.Errorf("response id %d does not match request id %d", response.ID, request.ID)
	}

	return nil
}
