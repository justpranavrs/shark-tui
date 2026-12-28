package sharkd

import (
	"encoding/json/v2"
	"fmt"
)

// maxFramesColumns is the maximum number of columns accepted by sharkd's
// frames method (column0 through column31).
const maxFramesColumns = 32

// FrameColumn identifies one packet-list column requested from frames.
type FrameColumn struct {
	// Format is the index of a standard column format in info.columns.
	// It is used when Custom is empty.
	Format int
	// Custom is a custom column definition in "<dfilter>:<occurrence>" form.
	// When non-empty it takes precedence over Format.
	Custom string
}

// MarshalJSON encodes standard columns as their format index and custom
// columns as strings.
func (c FrameColumn) MarshalJSON() ([]byte, error) {
	if c.Custom != "" {
		return json.Marshal(c.Custom)
	}

	return json.Marshal(c.Format)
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

// Frame contains the packet list information for a single frame.
type Frame struct {
	// Columns contains the column values for the frame.
	Columns []string `json:"c"`
	// Num is the frame number.
	Num int `json:"num"`
	// BG is the background color as a 6-digit hex string.
	BG string `json:"bg"`
	// FG is the foreground color as a 6-digit hex string.
	FG string `json:"fg"`
}

// FramesParams contains the parameters for a frames request.
type FramesParams struct {
	// Filter is the display filter expression for matching frames.
	Filter string `json:"filter,omitempty"`
	// Skip is the number of matching frames to skip.
	Skip int `json:"skip,omitempty"`
	// Limit is the maximum number of frames to return.
	Limit int `json:"limit,omitempty"`
	// Refs is a comma-separated list of sorted time reference frame numbers.
	Refs string `json:"refs,omitempty"`
	// Columns lists the requested packet-list columns in order. Sharkd expects
	// these as dynamic column0, column1, ... parameters.
	Columns []FrameColumn `json:"-"`
}

// MarshalJSON encodes FramesParams and its columns as sharkd expects.
func (p FramesParams) MarshalJSON() ([]byte, error) {
	if len(p.Columns) > maxFramesColumns {
		return nil, fmt.Errorf("frames supports at most %d columns", maxFramesColumns)
	}

	params := make(map[string]any, 4+len(p.Columns))
	if p.Filter != "" {
		params["filter"] = p.Filter
	}
	if p.Skip != 0 {
		params["skip"] = p.Skip
	}
	if p.Limit != 0 {
		params["limit"] = p.Limit
	}
	if p.Refs != "" {
		params["refs"] = p.Refs
	}
	for i, column := range p.Columns {
		params[fmt.Sprintf("column%d", i)] = column
	}

	return json.Marshal(params)
}

// FramesResult contains the result of a frames request.
type FramesResult []Frame

// FramesRequest represents a frames request sent to sharkd.
type FramesRequest = Request[FramesParams]

// FramesResponse represents a frames response returned by sharkd.
type FramesResponse = Response[FramesResult]
