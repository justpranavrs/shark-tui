package sharkd

import (
	"errors"
	"fmt"
	"sync"
)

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

// FrameBatch gets protocol tree information for multiple frames in one batch.
func (c *SharkdClient) FrameBatch(params FrameBatchParams) ([]*FrameResponse, error) {
	if c.stdin == nil || c.stdout == nil {
		return nil, errors.New("sharkd client is not running")
	}
	frameCount := len(params.Frames)
	if frameCount == 0 {
		return []*FrameResponse{}, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	stdin := c.stdin
	startID := c.lastID + 1
	c.lastID += frameCount
	responses := make([]*FrameResponse, frameCount)

	var (
		wg       sync.WaitGroup
		writeErr error
		readErr  error
		rpcErr   error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()

		for i := range frameCount {
			request := FrameRequest{
				JSONRPC: c.jsonRPCVersion,
				ID:      startID + i,
				Method:  MethodFrame,
				Params: FrameParams{
					Frame: params.Frames[i],
					Proto: params.Proto,
					Bytes: params.Bytes,
				},
			}
			if err := stdin.Encode(request); err != nil {
				writeErr = fmt.Errorf("encode request: %w", err)
				_ = stdin.Close()
				return
			}
		}
	}()
	go func() {
		defer wg.Done()

		for range frameCount {
			response := new(FrameResponse)
			if err := c.stdout.Decode(response); err != nil {
				readErr = fmt.Errorf("decode response: %w", err)
				_ = stdin.Close()
				return
			}

			offset := response.ID - startID
			if offset < 0 || offset >= frameCount {
				readErr = fmt.Errorf("response id %d does not match request id range %d..%d", response.ID, startID, startID+frameCount-1)
				_ = stdin.Close()
				return
			}
			if responses[offset] != nil {
				readErr = fmt.Errorf("duplicate response id %d", response.ID)
				_ = stdin.Close()
				return
			}

			responses[offset] = response
			if response.Error != nil && rpcErr == nil {
				rpcErr = response.Error
			}
		}
	}()
	wg.Wait()

	if writeErr != nil {
		return nil, writeErr
	}
	if readErr != nil {
		return nil, readErr
	}
	if rpcErr != nil {
		return responses, rpcErr
	}

	return responses, nil
}

// FrameParams contains the parameters for a frame request.
//
// Columns are intentionally omitted: frame details will be fetched in batches
// smaller than the frames list, so column selection does not belong here.
type FrameParams struct {
	// Frame is the number of the frame to request.
	Frame int `json:"frame"`
	// Proto requests the protocol tree for the frame.
	Proto bool `json:"proto,omitempty"`
	// Bytes requests the raw packet bytes for the frame.
	Bytes bool `json:"bytes,omitempty"`
}

// FrameBatchParams contains the parameters for a frame batch request.
type FrameBatchParams struct {
	// Frames lists the frame numbers to request.
	Frames []int
	// Proto requests the protocol tree for each frame.
	Proto bool
	// Bytes requests the raw packet bytes for each frame.
	Bytes bool
}

// FrameType identifies the type of a node in a frame's protocol tree.
type FrameType string

const (
	// FrameTypeProtocol marks a protocol node.
	FrameTypeProtocol FrameType = "proto"
	// FrameTypeURL marks a URL string node.
	FrameTypeURL FrameType = "url"
	// FrameTypeFrameNum marks a frame number node.
	FrameTypeFrameNum FrameType = "framenum"
)

// FrameTreeNode is a node in a frame's protocol tree.
type FrameTreeNode struct {
	// Label is the display text for the node.
	Label string `json:"l"`
	// Highlight is the byte range [start, length] in the frame.
	Highlight []int `json:"h,omitempty"`
	// Type is the node type, when present.
	Type FrameType `json:"t,omitempty"`
	// Filter is the display filter for the node.
	Filter string `json:"f,omitempty"`
	// FieldName is the abbreviated field name.
	FieldName string `json:"fn,omitempty"`
	// Subtree is the subtree type index.
	Subtree int `json:"e,omitempty"`
	// Nodes contains the child nodes.
	Nodes []FrameTreeNode `json:"n,omitempty"`
}

// Follower describes a followable protocol stream present in a frame.
type Follower struct {
	// Protocol is the layer protocol name.
	Protocol string `json:"protocol"`
	// Filter is the display filter for the stream.
	Filter string `json:"filter"`
	// Stream is the stream index, if the protocol has streams.
	Stream int `json:"stream,omitempty"`
	// SubStream is the substream index, if the protocol has substreams.
	SubStream int `json:"sub_stream,omitempty"`
}

// FrameResult contains the result of a frame request.
type FrameResult struct {
	// Tree contains the protocol tree nodes for the frame.
	Tree []FrameTreeNode `json:"tree,omitempty"`
	// Bytes contains the raw packet bytes for the frame. sharkd sends them
	// base64-encoded, which encoding/json decodes automatically into []byte.
	Bytes []byte `json:"bytes,omitempty"`
	// Followers lists the followable protocol streams present in the frame.
	Followers []Follower `json:"followers,omitempty"`
}

// FrameRequest represents a frame request sent to sharkd.
type FrameRequest = Request[FrameParams]

// FrameResponse represents a frame response returned by sharkd.
type FrameResponse = Response[FrameResult]
