package openai

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
	"sync"
)

const dataPrefix = "data: "
const doneSentinel = "[DONE]"

// Stream provides channel-based iteration over SSE streaming chunks.
// Create one via CreateChatCompletionStream or CreateCompletionStream.
type Stream struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
	chunk   *StreamChunk
	err     error
	mu      sync.Mutex
	closed  bool
}

// NewStream creates a new Stream from an SSE response body.
func NewStream(body io.ReadCloser) *Stream {
	return &Stream{
		body:    body,
		scanner: bufio.NewScanner(body),
	}
}

// Next advances the stream to the next chunk.
// Returns false when the stream is exhausted or an error occurs.
// Call Chunk() to get the current chunk, and Err() to check for errors.
func (s *Stream) Next() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return false
	}

	for s.scanner.Scan() {
		line := s.scanner.Text()

		if !strings.HasPrefix(line, dataPrefix) {
			continue
		}

		data := strings.TrimPrefix(line, dataPrefix)

		// Check for the done sentinel.
		if data == doneSentinel {
			return false
		}

		var chunk StreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			s.err = err
			return false
		}

		s.chunk = &chunk
		return true
	}

	if err := s.scanner.Err(); err != nil {
		s.err = err
	}

	return false
}

// Chunk returns the most recently read stream chunk.
// Only valid after Next() returns true.
func (s *Stream) Chunk() *StreamChunk {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chunk
}

// Err returns any error encountered during streaming.
func (s *Stream) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Close closes the underlying response body.
func (s *Stream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.body.Close()
}
