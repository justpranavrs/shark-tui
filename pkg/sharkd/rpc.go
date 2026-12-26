package sharkd

import "fmt"

// Method is a JSON-RPC method supported by sharkd.
type Method string

const (
	// MethodAnalyse lists the protocols found in a packet file and its start
	// and end times.
	MethodAnalyse Method = "analyse"
	// MethodBye ends the sharkd session. In console mode the process exits; in
	// daemon mode the connection terminates.
	MethodBye Method = "bye"
	// MethodCheck checks the validity of a field name or filter expression.
	MethodCheck Method = "check"
	// MethodComplete fetches the properties of fields or preferences matching a
	// partial or complete reference.
	MethodComplete Method = "complete"
	// MethodDownload gets decoded objects (exported objects, SSL secrets, or
	// RTP data); some downloaded data is base64 encoded.
	MethodDownload Method = "download"
	// MethodDumpconf lists one or all configuration parameters.
	MethodDumpconf Method = "dumpconf"
	// MethodFollow gets client and server information for a particular protocol
	// or stream plus the data payload carried by the specified protocol. The
	// payload is JSON-Base64 encoded to accommodate binary content.
	MethodFollow Method = "follow"
	// MethodFrame gets full information about a frame including the protocol
	// tree.
	MethodFrame Method = "frame"
	// MethodFrames gets packet list information for a range of packets.
	MethodFrames Method = "frames"
	// MethodInfo gets a list of format and statistics information types
	// available to sharkd clients.
	MethodInfo Method = "info"
	// MethodIntervals aggregates packet data to produce a count of the number of
	// frames and a sum of the number of bytes in each fixed time interval.
	MethodIntervals Method = "intervals"
	// MethodIograph creates a time-sequenced list of values for graphing.
	MethodIograph Method = "iograph"
	// MethodLoad loads a packet trace file for analysis.
	MethodLoad Method = "load"
	// MethodSetComment sets a comment in a frame for the duration of a sharkd
	// session. The capture file is not modified, so the comment is not
	// persistent.
	MethodSetComment Method = "setcomment"
	// MethodSetConf sets a preference for the duration of a sharkd session. The
	// preference file is not modified, so the setting is not persistent.
	MethodSetConf Method = "setconf"
	// MethodStatus gets basic information about the loaded file (name, size,
	// number of frames, etc.).
	MethodStatus Method = "status"
	// MethodTap sets up to 16 statistics taps and gets statistics from them. Tap
	// types include stats, nstat, conv, host, rtp-streams, rtp-analyse, eo,
	// expert, rtd, srt, and flow.
	MethodTap Method = "tap"
)

// Request represents a JSON-RPC 2.0 request sent to sharkd.
type Request[P any] struct {
	// JSONRPC is the JSON-RPC protocol version, which must be "2.0".
	JSONRPC string `json:"jsonrpc"`
	// ID identifies the request and is echoed in the matching response.
	ID int `json:"id"`
	// Method is the sharkd method to invoke.
	Method Method `json:"method"`
	// Params contains the method-specific parameters.
	Params P `json:"params,omitempty"`
}

// Response represents a JSON-RPC 2.0 response returned by sharkd.
type Response[R any] struct {
	// JSONRPC is the JSON-RPC protocol version, which must be "2.0".
	JSONRPC string `json:"jsonrpc"`
	// ID is the identifier of the request this response answers.
	ID int `json:"id"`
	// Result contains the method-specific result on success.
	Result R `json:"result,omitempty"`
	// Error contains the JSON-RPC error when the request fails.
	Error *Error `json:"error,omitempty"`
}

// ByeParams contains the parameters for a bye request.
type ByeParams struct{}

// ByeResult contains the result of a bye request.
type ByeResult struct {
	// Status is "OK" on success.
	Status string `json:"status"`
}

// ByeRequest represents a bye request sent to sharkd.
type ByeRequest = Request[ByeParams]

// ByeResponse represents a bye response returned by sharkd.
type ByeResponse = Response[ByeResult]

// FrameParams contains the parameters for a frame request.
type FrameParams struct {
	// Frame is the number of the frame to request.
	Frame int `json:"frame"`
	// Proto requests the protocol tree for the frame.
	Proto bool `json:"proto,omitempty"`
}

// FrameTreeNode is a node in a frame's protocol tree.
type FrameTreeNode struct {
	// Label is the display text for the node.
	Label string `json:"l"`
	// Highlight is the byte range [start, length] in the frame.
	Highlight []int `json:"h,omitempty"`
	// Type is the node type, such as "proto".
	Type string `json:"t,omitempty"`
	// Filter is the display filter for the node.
	Filter string `json:"f,omitempty"`
	// FieldName is the abbreviated field name.
	FieldName string `json:"fn,omitempty"`
	// Subtree is the subtree type index.
	Subtree int `json:"e,omitempty"`
	// Nodes contains the child nodes.
	Nodes []FrameTreeNode `json:"n,omitempty"`
}

// FrameResult contains the result of a frame request.
type FrameResult struct {
	// Tree contains the protocol tree nodes for the frame.
	Tree []FrameTreeNode `json:"tree,omitempty"`
}

// FrameRequest represents a frame request sent to sharkd.
type FrameRequest = Request[FrameParams]

// FrameResponse represents a frame response returned by sharkd.
type FrameResponse = Response[FrameResult]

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

// LoadParams contains the parameters for a load request.
type LoadParams struct {
	// File is the path and name of the packet trace file to load.
	File string `json:"file"`
}

// LoadResult contains the result of a load request.
type LoadResult struct {
	// Status is "OK" on success or a description of the failure.
	Status string `json:"status"`
	// Err is the error code when reading the loaded file fails.
	Err int `json:"err,omitempty"`
}

// LoadRequest represents a load request sent to sharkd.
type LoadRequest = Request[LoadParams]

// LoadResponse represents a load response returned by sharkd.
type LoadResponse = Response[LoadResult]

// StatusParams contains the parameters for a status request.
type StatusParams struct{}

// DisplayType is the display format of a packet list column.
type DisplayType string

const (
	// DisplayTypeValues displays values.
	DisplayTypeValues DisplayType = "U"
	// DisplayTypeStrings displays strings.
	DisplayTypeStrings DisplayType = "R"
	// DisplayTypeDetails displays details.
	DisplayTypeDetails DisplayType = "D"
)

// ColumnInfo describes a packet list column in sharkd's status result.
type ColumnInfo struct {
	// Title is the column title.
	Title string `json:"title"`
	// Format is the column format string.
	Format string `json:"format"`
	// Visible reports whether the column is visible.
	Visible bool `json:"visible"`
	// Display is the column display type.
	Display DisplayType `json:"display"`
}

// StatusResult contains the result of a status request.
type StatusResult struct {
	// Frames is the number of frames in the loaded file.
	Frames int `json:"frames"`
	// Duration is the duration of the loaded file in seconds.
	Duration float64 `json:"duration"`
	// Filename is the name of the loaded file.
	Filename string `json:"filename"`
	// Filesize is the size of the loaded file in bytes.
	Filesize int64 `json:"filesize"`
	// Columns lists the packet list column names.
	Columns []string `json:"columns"`
	// ColumnInfo lists the packet list column settings.
	ColumnInfo []ColumnInfo `json:"column_info"`
}

// StatusRequest represents a status request sent to sharkd.
type StatusRequest = Request[StatusParams]

// StatusResponse represents a status response returned by sharkd.
type StatusResponse = Response[StatusResult]

// Error represents a JSON-RPC 2.0 error returned by sharkd.
type Error struct {
	// Code is the JSON-RPC error code.
	Code ErrorCode `json:"code"`
	// Message provides a short description of the error.
	Message string `json:"message"`
	// Data contains optional additional information about the error.
	Data any `json:"data,omitempty"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("sharkd error %d: %s", e.Code, e.Message)
}

// ErrorCode is a JSON-RPC 2.0 error code.
type ErrorCode int

const (
	// ErrorCodeParseError indicates that invalid JSON was received.
	ErrorCodeParseError ErrorCode = -32700
	// ErrorCodeInvalidRequest indicates that the JSON sent is not a valid
	// Request object.
	ErrorCodeInvalidRequest ErrorCode = -32600
	// ErrorCodeMethodNotFound indicates that the method does not exist or is
	// not available.
	ErrorCodeMethodNotFound ErrorCode = -32601
	// ErrorCodeInvalidParams indicates that the method parameters are invalid.
	ErrorCodeInvalidParams ErrorCode = -32602
	// ErrorCodeInternalError indicates an internal JSON-RPC error.
	ErrorCodeInternalError ErrorCode = -32603
	// ErrorCodeServerError is the start of the range reserved for
	// implementation-defined server errors (-32000 to -32099).
	ErrorCodeServerError ErrorCode = -32000
)
