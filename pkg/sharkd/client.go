package sharkd

import (
	"bufio"
	"encoding/json"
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

// SharkdClient manages a sharkd process and its JSON-RPC communication.
type SharkdClient struct {
	// mu serializes requests to sharkd.
	mu sync.Mutex
	// cmd is the running sharkd process.
	cmd *exec.Cmd
	// stdin is the process's standard input pipe.
	stdin io.WriteCloser
	// stdout is the process's standard output pipe.
	stdout io.ReadCloser
	// jsonRPCVersion is the JSON-RPC protocol version sent with requests.
	jsonRPCVersion string
	// lastID is the identifier of the most recently sent request.
	lastID int
	// metadata holds cached information about the loaded capture file.
	metadata Metadata
}

// NewSharkdClient starts a sharkd process and verifies its greeting.
func NewSharkdClient() (*SharkdClient, error) {
	cmd := exec.Command("sharkd", "-")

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

	// sharkd writes its greeting to stderr. Read one buffered line to confirm
	// the process started before sending any JSON-RPC requests.
	stderrReader := bufio.NewReader(stderr)
	greeting, err := stderrReader.ReadString('\n')
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("read sharkd greeting: %w", err)
	}
	if strings.TrimSuffix(greeting, "\n") != SharkdGreeting {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("unexpected sharkd greeting: %q", greeting)
	}

	// TODO: Forward sharkd stderr to a logger instead of discarding it.
	go func() {
		_, _ = io.Copy(io.Discard, stderrReader)
	}()

	return &SharkdClient{
		cmd:            cmd,
		stdin:          stdin,
		stdout:         stdout,
		jsonRPCVersion: "2.0",
		lastID:         0,
	}, nil
}

// Bye asks sharkd to end the session.
func (c *SharkdClient) Bye() (*ByeResponse, error) {
	response := new(ByeResponse)
	if err := c.send(MethodBye, ByeParams{}, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}
	if response.Result.Status != "OK" {
		return response, fmt.Errorf("bye: %s", response.Result.Status)
	}

	return response, nil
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

// Frame gets protocol tree information for a frame.
func (c *SharkdClient) Frame(params FrameParams) (*FrameResponse, error) {
	response := new(FrameResponse)
	if err := c.send(MethodFrame, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// Frames gets packet list information for matching frames.
func (c *SharkdClient) Frames(params FramesParams) (*FramesResponse, error) {
	response := new(FramesResponse)
	if err := c.send(MethodFrames, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// Load loads the packet trace file at filename into sharkd.
func (c *SharkdClient) Load(filename string) (*LoadResponse, error) {
	response := new(LoadResponse)
	if err := c.send(MethodLoad, LoadParams{File: filename}, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}
	if response.Result.Status != "OK" {
		return response, fmt.Errorf("load file: %s", response.Result.Status)
	}

	c.metadata.Filename = filename

	return response, nil
}

// Status gets basic information about the loaded file.
func (c *SharkdClient) Status() (*StatusResponse, error) {
	response := new(StatusResponse)
	if err := c.send(MethodStatus, StatusParams{}, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	c.metadata.Columns = response.Result.Columns

	return response, nil
}

// send writes a JSON-RPC request to sharkd and decodes the response into
// response, checking that the response matches the request ID.
func (c *SharkdClient) send[R any](method Method, params any, response *Response[R]) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.stdin == nil || c.stdout == nil {
		return errors.New("sharkd client is not running")
	}

	c.lastID++
	request := Request[any]{
		JSONRPC: c.jsonRPCVersion,
		ID:      c.lastID,
		Method:  method,
		Params:  params,
	}

	if err := json.NewEncoder(c.stdin).Encode(request); err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	if err := json.NewDecoder(c.stdout).Decode(response); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if response.ID != request.ID {
		return fmt.Errorf("response id %d does not match request id %d", response.ID, request.ID)
	}

	return nil
}
