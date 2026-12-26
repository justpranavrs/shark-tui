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
