// Package http2 provides an HTTP/2 SSE (Server-Sent Events) streaming
// server and client.
package http2

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

// Server is an HTTP/2 SSE streaming server that broadcasts events
// to all connected clients.
type Server struct {
	mu      sync.RWMutex
	clients map[chan Event]struct{}
	mux     *http.ServeMux
}

// Event represents a single SSE event.
type Event struct {
	Type string
	Data string
}

// NewServer creates a new SSE streaming server.
func NewServer() *Server {
	s := &Server{
		clients: make(map[chan Event]struct{}),
		mux:     http.NewServeMux(),
	}
	s.mux.HandleFunc("/events", s.handleEvents)
	return s
}

// Handler returns the HTTP handler for mounting on a custom mux.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// Broadcast sends an event to all connected SSE clients.
func (s *Server) Broadcast(event Event) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for ch := range s.clients {
		select {
		case ch <- event:
		default:
			// Drop if client buffer is full.
		}
	}
}

// ClientCount returns the number of currently connected SSE clients.
func (s *Server) ClientCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.clients)
}

// handleEvents serves the SSE endpoint.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	ch := make(chan Event, 64)

	s.mu.Lock()
	s.clients[ch] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-ch:
			if !ok {
				return
			}
			_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, event.Data)
			if err != nil {
				log.Printf("http2: write error: %v", err)
				return
			}
			flusher.Flush()
		}
	}
}
