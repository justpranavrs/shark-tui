package sharkd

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

// StatusParams contains the parameters for a status request.
type StatusParams struct{}

// CustomColumnFormatPrefix identifies sharkd's custom column format in
// status.column_info.
const CustomColumnFormatPrefix = "%Cus:"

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
