package sharkd

// Check checks the validity of a field name or filter expression.
func (c *SharkdClient) Check(params CheckParams) (*CheckResponse, error) {
	response := new(CheckResponse)
	if err := c.send(MethodCheck, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// CheckParams contains the parameters for a check request.
type CheckParams struct {
	// Field is the fully qualified field reference to check.
	Field string `json:"field,omitempty"`
	// Filter is the display filter expression to check.
	Filter string `json:"filter,omitempty"`
}

// CheckResult contains the result of a check request.
type CheckResult struct {
	// Field is the validation result when checking a field.
	Field string `json:"field,omitempty"`
	// Filter is the validation result when checking a filter.
	Filter string `json:"filter,omitempty"`
	// Status is "OK" on success.
	Status string `json:"status,omitempty"`
}

// CheckRequest represents a check request sent to sharkd.
type CheckRequest = Request[CheckParams]

// CheckResponse represents a check response returned by sharkd.
type CheckResponse = Response[CheckResult]
