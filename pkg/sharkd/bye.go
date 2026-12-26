package sharkd

import "fmt"

// Bye asks sharkd to end the session.
func (c *SharkdClient) Bye() (*ByeResponse, error) {
	response := new(ByeResponse)
	if err := c.send(MethodBye, ByeParams{}, response); err != nil {
		return nil, err
	}
	if response.Error != nil {
		return response, response.Error
	}
	if response.Result.Status != "OK" {
		return response, fmt.Errorf("bye: %s", response.Result.Status)
	}

	return response, nil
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
