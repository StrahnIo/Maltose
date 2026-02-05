// Package grpc provides a bidirectional streaming client for StreamService.
package grpc

import (
	"context"
	"io"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	streampb "github.com/leviackerman/maltose/proto/stream/v1"
)

// StreamClient is an OOP-style client for the StreamService.
// Create one with NewStreamClient, then call StreamEvents to get
// send/receive handles.
type StreamClient struct {
	conn   *grpc.ClientConn
	client streampb.StreamServiceClient
	mu     sync.Mutex
	closed bool
}

// NewStreamClient creates a new StreamClient connected to the given target.
// Uses an insecure connection by default; pass grpc.WithTransportCredentials
// via opts to customize.
func NewStreamClient(ctx context.Context, target string, opts ...grpc.DialOption) (*StreamClient, error) {
	defaultOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	allOpts := append(defaultOpts, opts...)

	conn, err := grpc.DialContext(ctx, target, allOpts...)
	if err != nil {
		return nil, err
	}

	return &StreamClient{
		conn:   conn,
		client: streampb.NewStreamServiceClient(conn),
	}, nil
}

// StreamEvents opens a bidirectional event stream and returns handles
// for sending and receiving events independently.
func (c *StreamClient) StreamEvents(ctx context.Context) (*StreamEventSender, *StreamEventReceiver, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, nil, io.ErrClosedPipe
	}

	stream, err := c.client.StreamEvents(ctx)
	if err != nil {
		return nil, nil, err
	}

	sender := &StreamEventSender{
		stream: stream,
		mu:     sync.Mutex{},
	}

	receiver := &StreamEventReceiver{
		stream: stream,
		events: make(chan *streampb.StreamEvent, 64),
		done:   make(chan struct{}),
	}

	// Start a goroutine to receive events into the channel.
	go receiver.run()

	return sender, receiver, nil
}

// Close tears down the client connection.
func (c *StreamClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.conn.Close()
}

// StreamEventSender handles sending events into the stream.
type StreamEventSender struct {
	stream streampb.StreamService_StreamEventsClient
	mu     sync.Mutex
}

// Send sends a single event into the stream.
func (s *StreamEventSender) Send(event *streampb.StreamEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stream.Send(event)
}

// CloseSend closes the send side of the stream.
func (s *StreamEventSender) CloseSend() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stream.CloseSend()
}

// StreamEventReceiver handles receiving events from the stream.
type StreamEventReceiver struct {
	stream streampb.StreamService_StreamEventsClient
	events chan *streampb.StreamEvent
	done   chan struct{}
	once   sync.Once
}

// Events returns a read-only channel of received events.
func (r *StreamEventReceiver) Events() <-chan *streampb.StreamEvent {
	return r.events
}

// run receives events from the stream and pushes them into the channel.
func (r *StreamEventReceiver) run() {
	defer close(r.events)
	for {
		event, err := r.stream.Recv()
		if err != nil {
			return
		}
		select {
		case r.events <- event:
		case <-r.done:
			return
		}
	}
}

// Close stops the receiver goroutine.
func (r *StreamEventReceiver) Close() {
	r.once.Do(func() {
		close(r.done)
	})
}
