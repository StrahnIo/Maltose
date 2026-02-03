// Package grpc provides a bidirectional streaming server and client
// for the StreamService defined in proto/stream/v1.
package grpc

import (
	"fmt"
	"io"
	"log"
	"sync"
	"sync/atomic"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	streampb "github.com/leviackerman/maltose/proto/stream/v1"
)

// StreamServer implements the bidirectional StreamService.
type StreamServer struct {
	streampb.UnimplementedStreamServiceServer

	mu      sync.RWMutex
	clients map[string]map[chan *streampb.StreamEvent]struct{}
	nextID  atomic.Int64
}

// NewStreamServer creates a new StreamServer.
func NewStreamServer() *StreamServer {
	return &StreamServer{
		clients: make(map[string]map[chan *streampb.StreamEvent]struct{}),
	}
}

// Register registers the StreamServer with the given gRPC server.
func (s *StreamServer) Register(srv *grpc.Server) {
	streampb.RegisterStreamServiceServer(srv, s)
}

// StreamEvents handles a bidirectional streaming RPC.
// It receives events from the client and broadcasts them to all connected peers.
func (s *StreamServer) StreamEvents(stream streampb.StreamService_StreamEventsServer) error {
	// Register this client's broadcast channel.
	ch := make(chan *streampb.StreamEvent, 64)
	clientID := stream.Context().Value(clientIDKey{})

	s.mu.Lock()
	id := s.nextID.Add(1)
	cid := ""
	if idStr, ok := clientID.(string); ok {
		cid = idStr
	}
	key := cid
	if key == "" {
		key = fmt.Sprintf("client-%d", id)
	}
	if _, ok := s.clients[key]; !ok {
		s.clients[key] = make(map[chan *streampb.StreamEvent]struct{})
	}
	s.clients[key][ch] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients[key], ch)
		if len(s.clients[key]) == 0 {
			delete(s.clients, key)
		}
		s.mu.Unlock()
		close(ch)
	}()

	// Receive events from the client and broadcast.
	go func() {
		for {
			event, err := stream.Recv()
			if err != nil {
				if err != io.EOF && !isCanceled(err) {
					log.Printf("grpc: receive error from %s: %v", key, err)
				}
				return
			}
			s.broadcast(event, key)
		}
	}()

	// Send broadcast events back to this client.
	for event := range ch {
		if err := stream.Send(event); err != nil {
			if !isCanceled(err) {
				log.Printf("grpc: send error to %s: %v", key, err)
			}
			return err
		}
	}
	return nil
}

// broadcast sends an event to all connected clients except the sender.
func (s *StreamServer) broadcast(event *streampb.StreamEvent, senderKey string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for key, chans := range s.clients {
		if key == senderKey {
			continue
		}
		for ch := range chans {
			select {
			case ch <- event:
			default:
				// Drop if buffer is full.
			}
		}
	}
}

// isCanceled checks if the error is a context cancellation or stream closed.
func isCanceled(err error) bool {
	return status.Code(err) == codes.Canceled ||
		status.Code(err) == codes.Unavailable ||
		err == io.EOF
}

// Context key types for storing metadata.
type clientIDKey struct{}
