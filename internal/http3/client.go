// Package http3 provides a QUIC-based streaming client using HTTP/3.
package http3

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

// Client is an HTTP/3 QUIC streaming client.
// Create one with NewClient, then call OpenStream to get a bidirectional
// QUIC stream for reading and writing.
type Client struct {
	conn   *quic.Conn
	mu     sync.Mutex
	closed bool
}

// NewClient dials a QUIC connection to the given server address.
// The address should be in the form "host:port" (e.g., "localhost:4433").
func NewClient(addr string) (*Client, error) {
	tlsConf := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"maltose"},
	}

	conn, err := quic.DialAddr(context.Background(), addr, tlsConf, nil)
	if err != nil {
		return nil, fmt.Errorf("http3: dial %s: %w", addr, err)
	}

	return &Client{conn: conn}, nil
}

// OpenStream opens a new bidirectional QUIC stream.
// Returns a Stream that implements io.ReadWriteCloser.
func (c *Client) OpenStream(ctx context.Context) (Stream, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, io.ErrClosedPipe
	}
	c.mu.Unlock()

	qStream, err := c.conn.OpenStreamSync(ctx)
	if err != nil {
		return nil, fmt.Errorf("http3: open stream: %w", err)
	}

	return &quicStream{
		stream: qStream,
	}, nil
}

// Close closes the QUIC connection.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.conn.CloseWithError(quic.ApplicationErrorCode(0), "client closing")
}

// Stream is a bidirectional QUIC stream with read/write/close.
type Stream interface {
	io.ReadWriteCloser
	SetDeadline(t time.Time) error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

// quicStream wraps a quic.Stream to satisfy the Stream interface.
type quicStream struct {
	stream *quic.Stream
}

func (s *quicStream) Read(b []byte) (int, error)  { return s.stream.Read(b) }
func (s *quicStream) Write(b []byte) (int, error) { return s.stream.Write(b) }
func (s *quicStream) Close() error                { return s.stream.Close() }
func (s *quicStream) SetDeadline(t time.Time) error {
	return s.stream.SetDeadline(t)
}
func (s *quicStream) SetReadDeadline(t time.Time) error {
	return s.stream.SetReadDeadline(t)
}
func (s *quicStream) SetWriteDeadline(t time.Time) error {
	return s.stream.SetWriteDeadline(t)
}
