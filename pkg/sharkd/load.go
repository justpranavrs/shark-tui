package sharkd

import "fmt"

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
