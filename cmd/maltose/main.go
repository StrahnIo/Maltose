// Command maltose is the main entry point for the Maltose service.
// It initializes the TCP stack and streaming clients (gRPC, HTTP/2, HTTP/3),
// then waits for a shutdown signal.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	maltosegrpc "github.com/leviackerman/maltose/internal/grpc"
	maltosehttp2 "github.com/leviackerman/maltose/internal/http2"
	maltosehttp3 "github.com/leviackerman/maltose/internal/http3"
	maltoseopenai "github.com/leviackerman/maltose/internal/openai"
	maltosetcp "github.com/leviackerman/maltose/internal/tcp"
	streampb "github.com/leviackerman/maltose/proto/stream/v1"
)

func main() {
	grpcTarget := flag.String("grpc-target", "", "gRPC server target (e.g., localhost:9090)")
	http2Target := flag.String("http2-target", "", "HTTP/2 SSE server URL (e.g., http://localhost:8080/events)")
	http3Target := flag.String("http3-target", "", "HTTP/3 server address (e.g., localhost:4433)")
	openAIKey := flag.String("openai-api-key", "", "OpenAI API key for chat completions")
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect gRPC streaming client if a target was specified.
	if *grpcTarget != "" {
		go connectGRPC(ctx, *grpcTarget)
	}

	// Connect HTTP/2 SSE client if a target was specified.
	if *http2Target != "" {
		go connectHTTP2(ctx, *http2Target)
	}

	// Connect HTTP/3 QUIC client if a target was specified.
	if *http3Target != "" {
		go connectHTTP3(ctx, *http3Target)
	}

	// Initialize OpenAI client if an API key was provided.
	if *openAIKey != "" {
		go runOpenAI(ctx, *openAIKey)
	}

	// Wait for shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("signal: received %v, shutting down", sig)

	cancel()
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

// connectGRPC connects the gRPC streaming client and streams events.
func connectGRPC(ctx context.Context, target string) {
	client, err := maltosegrpc.NewStreamClient(ctx, target)
	if err != nil {
		log.Printf("grpc: failed to connect to %s: %v", target, err)
		return
	}
	defer client.Close()

	sender, receiver, err := client.StreamEvents(ctx)
	if err != nil {
		log.Printf("grpc: failed to open stream to %s: %v", target, err)
		return
	}
	defer receiver.Close()
	defer sender.CloseSend()

	log.Printf("grpc: connected to %s", target)

	go func() {
		for event := range receiver.Events() {
			log.Printf("grpc: received event type=%s from=%s", event.EventType, event.ClientId)
		}
	}()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := sender.Send(&streampb.StreamEvent{
				ClientId:  "maltose-client",
				EventType: "ping",
				Payload:   []byte("hello"),
			})
			if err != nil {
				log.Printf("grpc: send error: %v", err)
				return
			}
		}
	}
}

// connectHTTP2 connects the HTTP/2 SSE client and streams events.
func connectHTTP2(ctx context.Context, url string) {
	client, err := maltosehttp2.NewClient(ctx, url)
	if err != nil {
		log.Printf("http2: failed to connect to %s: %v", url, err)
		return
	}
	defer client.Close()

	log.Printf("http2: connected to %s", url)

	for event := range client.Events() {
		log.Printf("http2: received event type=%s data=%s", event.Type, event.Data)
	}
}

// connectHTTP3 connects the HTTP/3 QUIC client and streams data.
func connectHTTP3(ctx context.Context, addr string) {
	client, err := maltosehttp3.NewClient(addr)
	if err != nil {
		log.Printf("http3: failed to connect to %s: %v", addr, err)
		return
	}
	defer client.Close()

	log.Printf("http3: connected to %s", addr)

	stream, err := client.OpenStream(ctx)
	if err != nil {
		log.Printf("http3: failed to open stream: %v", err)
		return
	}
	defer stream.Close()

	_, err = stream.Write([]byte("hello from maltose"))
	if err != nil {
		log.Printf("http3: write error: %v", err)
		return
	}

	buf := make([]byte, 4096)
	n, err := stream.Read(buf)
	if err != nil {
		log.Printf("http3: read error: %v", err)
		return
	}
	log.Printf("http3: received response: %s", string(buf[:n]))
}

// runOpenAI creates an OpenAI client and sends a demo chat completion.
func runOpenAI(ctx context.Context, apiKey string) {
	client := maltoseopenai.NewClient(apiKey)

	resp, err := client.CreateChatCompletion(ctx, maltoseopenai.ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []maltoseopenai.Message{
			{Role: maltoseopenai.RoleUser, Content: "Say hello in one word."},
		},
		MaxTokens:   10,
		Temperature: 0,
	})
	if err != nil {
		log.Printf("openai: chat completion error: %v", err)
		return
	}

	if len(resp.Choices) > 0 {
		log.Printf("openai: response: %s", resp.Choices[0].Message.Content)
	}
	if resp.Usage != nil {
		log.Printf("openai: tokens: %d prompt + %d completion = %d total",
			resp.Usage.PromptTokens, resp.Usage.CompletionTokens, resp.Usage.TotalTokens)
	}
}
