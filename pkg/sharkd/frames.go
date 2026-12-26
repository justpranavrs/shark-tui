package sharkd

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
}

// FramesResult contains the result of a frames request.
type FramesResult []Frame

// FramesRequest represents a frames request sent to sharkd.
type FramesRequest = Request[FramesParams]

// FramesResponse represents a frames response returned by sharkd.
type FramesResponse = Response[FramesResult]
