package openai

import "context"

const chatCompletionsPath = "/chat/completions"

// CreateChatCompletion sends a non-streaming Chat Completion request.
func (c *Client) CreateChatCompletion(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	req.Stream = false

	var resp ChatResponse
	if err := c.do(ctx, httpMethodPost, chatCompletionsPath, &req, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateChatCompletionStream sends a streaming Chat Completion request
// and returns a Stream for consuming SSE chunks.
func (c *Client) CreateChatCompletionStream(ctx context.Context, req ChatRequest) (*Stream, error) {
	req.Stream = true

	body, err := c.doStream(ctx, httpMethodPost, chatCompletionsPath, &req)
	if err != nil {
		return nil, err
	}

	return NewStream(body), nil
}
