package sharkd

// Info gets format and statistics information types available to sharkd
// clients.
func (c *SharkdClient) Info() (*InfoResponse, error) {
	response := new(InfoResponse)
	if err := c.send(MethodInfo, InfoParams{}, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// InfoParams contains the parameters for an info request.
type InfoParams struct{}

// InfoColumn describes a standard packet list column format.
type InfoColumn struct {
	// Name is the display name of the column format.
	Name string `json:"name"`
	// Format is the column format specifier.
	Format string `json:"format"`
}

// InfoResult contains the result of an info request.
type InfoResult struct {
	// Columns lists the available column formats in sharkd's format-index order.
	Columns []InfoColumn `json:"columns"`
}

// InfoRequest represents an info request sent to sharkd.
type InfoRequest = Request[InfoParams]

// InfoResponse represents an info response returned by sharkd.
type InfoResponse = Response[InfoResult]
