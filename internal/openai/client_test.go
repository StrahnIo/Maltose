package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// testServer creates an httptest.Server that responds to the given path
// with the given status code and body.
func testServer(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
}

// testServerWithHandler creates an httptest.Server with a custom handler.
func testServerWithHandler(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

func TestNewClient(t *testing.T) {
	c := NewClient("sk-test")
	if c.apiKey != "sk-test" {
		t.Errorf("expected apiKey sk-test, got %s", c.apiKey)
	}
	if c.baseURL.String() != defaultBaseURL {
		t.Errorf("expected baseURL %s, got %s", defaultBaseURL, c.baseURL.String())
	}
	if c.userAgent != defaultUserAgent {
		t.Errorf("expected userAgent %s, got %s", defaultUserAgent, c.userAgent)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	customURL := "https://example.com/v1"
	customUA := "custom-agent"

	c := NewClient("sk-test",
		WithBaseURL(customURL),
		WithUserAgent(customUA),
	)

	if c.baseURL.String() != customURL {
		t.Errorf("expected baseURL %s, got %s", customURL, c.baseURL.String())
	}
	if c.userAgent != customUA {
		t.Errorf("expected userAgent %s, got %s", customUA, c.userAgent)
	}
}

func TestNewClientWithHTTPClient(t *testing.T) {
	hc := &http.Client{Timeout: 5 * time.Second}
	c := NewClient("sk-test", WithHTTPClient(hc))
	if c.httpClient.Timeout != 5*time.Second {
		t.Errorf("expected timeout 5s, got %v", c.httpClient.Timeout)
	}
}

func TestCreateChatCompletion(t *testing.T) {
	expectedContent := "Hello! How can I help you today?"

	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		// Verify request headers.
		if r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("expected Bearer sk-test, got %s", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}

		// Verify request body.
		var req ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Stream {
			t.Error("expected Stream to be false for non-streaming request")
		}
		if req.Model != "gpt-4o-mini" {
			t.Errorf("expected model gpt-4o-mini, got %s", req.Model)
		}

		// Respond.
		resp := ChatResponse{
			ID:      "chatcmpl-123",
			Object:  "chat.completion",
			Created: time.Now().Unix(),
			Model:   "gpt-4o-mini",
			Choices: []Choice{
				{
					Index: 0,
					Message: Message{
						Role:    RoleAssistant,
						Content: expectedContent,
					},
					FinishReason: FinishReasonStop,
				},
			},
			Usage: &Usage{
				PromptTokens:     10,
				CompletionTokens: 8,
				TotalTokens:      18,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	resp, err := client.CreateChatCompletion(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Say hello"},
		},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletion failed: %v", err)
	}

	if len(resp.Choices) != 1 {
		t.Fatalf("expected 1 choice, got %d", len(resp.Choices))
	}
	if resp.Choices[0].Message.Content != expectedContent {
		t.Errorf("expected content %q, got %q", expectedContent, resp.Choices[0].Message.Content)
	}
	if resp.Usage.TotalTokens != 18 {
		t.Errorf("expected 18 total tokens, got %d", resp.Usage.TotalTokens)
	}
}

func TestCreateChatCompletion_Error(t *testing.T) {
	server := testServer(http.StatusUnauthorized, `{"error": {"message": "Incorrect API key", "type": "authentication_error"}}`)
	defer server.Close()

	client := NewClient("sk-bad", WithBaseURL(server.URL))
	_, err := client.CreateChatCompletion(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Hello"},
		},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "401") && !strings.Contains(err.Error(), "Unauthorized") {
		t.Errorf("expected auth error, got: %v", err)
	}
}

func TestCreateChatCompletionStream(t *testing.T) {
	chunks := []string{
		`data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{"role":"assistant"},"finish_reason":null}]}`,
		`data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}`,
		`data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{"content":"!"},"finish_reason":null}]}`,
		`data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"gpt-4o-mini","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		"data: [DONE]",
	}

	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		for _, chunk := range chunks {
			fmt.Fprint(w, chunk+"\n\n")
			w.(http.Flusher).Flush()
		}
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	stream, err := client.CreateChatCompletionStream(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Say hello"},
		},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletionStream failed: %v", err)
	}
	defer stream.Close()

	var contents []string
	for stream.Next() {
		chunk := stream.Chunk()
		if len(chunk.Choices) > 0 {
			contents = append(contents, chunk.Choices[0].Delta.Content)
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream error: %v", err)
	}

	expected := []string{"", "Hello", "!", ""}
	if len(contents) != len(expected) {
		t.Fatalf("expected %d chunks, got %d: %v", len(expected), len(contents), contents)
	}
	for i, c := range contents {
		if c != expected[i] {
			t.Errorf("chunk %d: expected %q, got %q", i, expected[i], c)
		}
	}
}

func TestCreateCompletion(t *testing.T) {
	expectedText := "Once upon a time, in a land far away..."

	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		var req CompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.Stream {
			t.Error("expected Stream to be false for non-streaming request")
		}

		resp := CompletionResponse{
			ID:      "cmpl-123",
			Object:  "text_completion",
			Created: time.Now().Unix(),
			Model:   "gpt-3.5-turbo-instruct",
			Choices: []CompletionChoice{
				{
					Text:         expectedText,
					Index:        0,
					FinishReason: FinishReasonStop,
				},
			},
			Usage: &Usage{
				PromptTokens:     5,
				CompletionTokens: 10,
				TotalTokens:      15,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	resp, err := client.CreateCompletion(context.Background(), CompletionRequest{
		Model:  "gpt-3.5-turbo-instruct",
		Prompt: "Once upon a time",
	})
	if err != nil {
		t.Fatalf("CreateCompletion failed: %v", err)
	}

	if len(resp.Choices) != 1 {
		t.Fatalf("expected 1 choice, got %d", len(resp.Choices))
	}
	if resp.Choices[0].Text != expectedText {
		t.Errorf("expected text %q, got %q", expectedText, resp.Choices[0].Text)
	}
}

func TestCreateCompletionStream(t *testing.T) {
	chunks := []string{
		`data: {"id":"cmpl-123","object":"text_completion.chunk","created":1234567890,"model":"gpt-3.5-turbo-instruct","choices":[{"index":0,"delta":{"text":"Once upon"},"finish_reason":null}]}`,
		`data: {"id":"cmpl-123","object":"text_completion.chunk","created":1234567890,"model":"gpt-3.5-turbo-instruct","choices":[{"index":0,"delta":{"text":" a time"},"finish_reason":null}]}`,
		"data: [DONE]",
	}

	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		for _, chunk := range chunks {
			fmt.Fprint(w, chunk+"\n\n")
			w.(http.Flusher).Flush()
		}
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	stream, err := client.CreateCompletionStream(context.Background(), CompletionRequest{
		Model:  "gpt-3.5-turbo-instruct",
		Prompt: "Once upon a time",
	})
	if err != nil {
		t.Fatalf("CreateCompletionStream failed: %v", err)
	}
	defer stream.Close()

	var texts []string
	for stream.Next() {
		chunk := stream.Chunk()
		if len(chunk.Choices) > 0 {
			texts = append(texts, chunk.Choices[0].Delta.Content)
		}
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream error: %v", err)
	}

	if len(texts) != 2 {
		t.Fatalf("expected 2 chunks, got %d: %v", len(texts), texts)
	}
}

func TestStream_EmptyBody(t *testing.T) {
	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		// No data, just close.
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	stream, err := client.CreateChatCompletionStream(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletionStream failed: %v", err)
	}
	defer stream.Close()

	if stream.Next() {
		t.Error("expected no chunks from empty body")
	}
	if err := stream.Err(); err != nil {
		t.Errorf("expected no error, got: %v", err)
	}
}

func TestStream_MalformedJSON(t *testing.T) {
	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "data: {invalid json}\n\n")
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	stream, err := client.CreateChatCompletionStream(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletionStream failed: %v", err)
	}
	defer stream.Close()

	if stream.Next() {
		t.Error("expected Next to return false on malformed JSON")
	}
	if stream.Err() == nil {
		t.Error("expected error on malformed JSON")
	}
}

func TestStream_Close(t *testing.T) {
	server := testServerWithHandler(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "data: {\"object\":\"chat.completion.chunk\"}\n\n")
	})
	defer server.Close()

	client := NewClient("sk-test", WithBaseURL(server.URL))
	stream, err := client.CreateChatCompletionStream(context.Background(), ChatRequest{
		Model: "gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Hi"},
		},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletionStream failed: %v", err)
	}

	// Close should be idempotent.
	if err := stream.Close(); err != nil {
		t.Errorf("first close: %v", err)
	}
	if err := stream.Close(); err != nil {
		t.Errorf("second close (idempotent): %v", err)
	}
}

func TestClientOptions_InvalidBaseURL(t *testing.T) {
	// WithBaseURL should silently ignore invalid URLs.
	c := NewClient("sk-test", WithBaseURL("://invalid"))
	if c.baseURL.String() != defaultBaseURL {
		t.Errorf("expected baseURL to remain default, got %s", c.baseURL.String())
	}
}
