// Command maltose is the main entry point for the Maltose service.
// It starts a TCP listener, gRPC streaming server, and HTTP/2 SSE server,
// then waits for a shutdown signal.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/grpc"

	maltosegrpc "github.com/leviackerman/maltose/internal/grpc"
	maltosehttp2 "github.com/leviackerman/maltose/internal/http2"
	maltosetcp "github.com/leviackerman/maltose/internal/tcp"
)

func main() {
	grpcPort := flag.Int("grpc-port", 9090, "gRPC server port")
	httpPort := flag.Int("http-port", 8080, "HTTP/2 SSE server port")
	tcpPort := flag.Int("tcp-port", 0, "TCP stack listener port (0 = disabled)")
	flag.Parse()

	// Initialize the TCP stack.
	stack := maltosetcp.NewNetStack()
	defer stack.Close()

	// Start TCP listener if a port was specified.
	if *tcpPort > 0 {
		listener, err := stack.Listen("tcp", fmt.Sprintf(":%d", *tcpPort))
		if err != nil {
			log.Fatalf("tcp: failed to listen on port %d: %v", *tcpPort, err)
		}
		defer listener.Close()
		log.Printf("tcp: listening on :%d", *tcpPort)

		go acceptLoop(listener)
	}

	// Start gRPC server.
	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%d", *grpcPort))
	if err != nil {
		log.Fatalf("grpc: failed to listen on port %d: %v", *grpcPort, err)
	}

	grpcServer := grpc.NewServer()
	streamServer := maltosegrpc.NewStreamServer()
	streamServer.Register(grpcServer)

	go func() {
		log.Printf("grpc: listening on :%d", *grpcPort)
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatalf("grpc: serve error: %v", err)
		}
	}()

	// Start HTTP/2 SSE server.
	sseServer := maltosehttp2.NewServer()
	h2Handler := h2c.NewHandler(sseServer.Handler(), &http2.Server{})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", *httpPort),
		Handler: h2Handler,
	}

	go func() {
		log.Printf("http2: listening on :%d", *httpPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http2: serve error: %v", err)
		}
	}()

	// Start a goroutine to periodically broadcast a heartbeat event.
	go heartbeat(sseServer)

	// Wait for shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("signal: received %v, shutting down", sig)

	// Graceful shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	grpcServer.GracefulStop()
	httpServer.Shutdown(ctx)

	log.Println("shutdown complete")
}

// acceptLoop accepts connections from the TCP listener and logs them.
func acceptLoop(l maltosetcp.Listener) {
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("tcp: accept error: %v", err)
			return
		}
		log.Printf("tcp: accepted connection from %s", conn.RemoteAddr())
		conn.Close()
	}
}

// heartbeat sends a periodic heartbeat event to all SSE clients.
func heartbeat(s *maltosehttp2.Server) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		s.Broadcast(maltosehttp2.Event{
			Type: "heartbeat",
			Data: time.Now().UTC().Format(time.RFC3339),
		})
	}
}
