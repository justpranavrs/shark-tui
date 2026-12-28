package sharkd

// Complete fetches the properties of fields matching a partial or complete
// field reference.
func (c *SharkdClient) Complete(params CompleteParams) (*CompleteResponse, error) {
	response := new(CompleteResponse)
	if err := c.send(MethodComplete, params, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}

	return response, nil
}

// CompleteParams contains the parameters for a complete request.
type CompleteParams struct {
	// Field is the full or partial field reference to complete.
	Field string `json:"field"`
}

// CompleteField describes a field returned by a complete request.
type CompleteField struct {
	// FieldReference is the abbreviated field reference.
	FieldReference string `json:"f"`
	// FieldType is the numeric field type.
	FieldType int `json:"t"`
	// FieldName is the display name of the field.
	FieldName string `json:"n"`
}

// CompleteResult contains the result of a complete request.
type CompleteResult struct {
	// Field contains the fields matching the requested field reference.
	Field []CompleteField `json:"field,omitempty"`
}

// CompleteRequest represents a complete request sent to sharkd.
type CompleteRequest = Request[CompleteParams]

// CompleteResponse represents a complete response returned by sharkd.
type CompleteResponse = Response[CompleteResult]
