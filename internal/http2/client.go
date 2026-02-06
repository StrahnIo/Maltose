// Package http2 provides an HTTP/2 SSE streaming client.
package http2

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Client connects to an SSE endpoint and streams events.
type Client struct {
	url    string
	events chan Event
	done   chan struct{}
	once   sync.Once
}

// NewClient creates a new SSE client that connects to the given URL.
func NewClient(ctx context.Context, url string) (*Client, error) {
	c := &Client{
		url:    url,
		events: make(chan Event, 64),
		done:   make(chan struct{}),
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("http2: failed to create request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http2: failed to connect: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("http2: unexpected status: %s", resp.Status)
	}

	go c.run(resp.Body)
	return c, nil
}

// Events returns a read-only channel of received SSE events.
func (c *Client) Events() <-chan Event {
	return c.events
}

// Close disconnects the client.
func (c *Client) Close() error {
	c.once.Do(func() {
		close(c.done)
	})
	return nil
}

// run reads the SSE stream and pushes events into the channel.
func (c *Client) run(body io.ReadCloser) {
	defer body.Close()
	defer close(c.events)

	scanner := bufio.NewScanner(body)
	var current Event

	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case strings.HasPrefix(line, "event: "):
			current.Type = strings.TrimPrefix(line, "event: ")

		case strings.HasPrefix(line, "data: "):
			current.Data = strings.TrimPrefix(line, "data: ")

		case line == "":
			// Empty line marks the end of an event.
			if current.Type != "" || current.Data != "" {
				select {
				case c.events <- current:
				case <-c.done:
					return
				}
				current = Event{}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		select {
		case c.events <- Event{Type: "error", Data: err.Error()}:
		case <-c.done:
		}
	}
}
