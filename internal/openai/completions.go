package openai

import "context"

const completionsPath = "/completions"

// CreateCompletion sends a non-streaming legacy Completion request.
func (c *Client) CreateCompletion(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	req.Stream = false

	var resp CompletionResponse
	if err := c.do(ctx, httpMethodPost, completionsPath, &req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateCompletionStream sends a streaming legacy Completion request
// and returns a Stream for consuming SSE chunks.
func (c *Client) CreateCompletionStream(ctx context.Context, req CompletionRequest) (*Stream, error) {
	req.Stream = true

	body, err := c.doStream(ctx, httpMethodPost, completionsPath, &req)
	if err != nil {
		return nil, err
	}

	return NewStream(body), nil
}
