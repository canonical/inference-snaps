package common

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/fallbackserver"
)

func processTestStream(body string) (*openai.ChatCompletionMessageParamUnion, error) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	c := chatClient{oaiClient: openai.NewClient(option.WithBaseURL(server.URL), option.WithMaxRetries(0))}
	stream := c.oaiClient.Chat.Completions.NewStreaming(context.Background(), openai.ChatCompletionNewParams{})
	return c.processStream(stream)
}

func TestProcessStreamEmpty(t *testing.T) {
	wantErr := "server returned an empty response\n\n" + SuggestServerLogs()
	for name, body := range map[string]string{
		"no events": "",
		"done only": "data: [DONE]\n\n",
	} {
		t.Run(name, func(t *testing.T) {
			msg, err := processTestStream(body)
			if err == nil || err.Error() != wantErr {
				t.Fatalf("expected error %q, got %v (message %v)", wantErr, err, msg)
			}
		})
	}
}

func TestProcessStreamEmptyContent(t *testing.T) {
	msg, err := processTestStream("data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"\"}}]}\n\ndata: [DONE]\n\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg == nil || msg.OfAssistant == nil {
		t.Fatalf("expected an assistant message, got %v", msg)
	}
	if !msg.OfAssistant.Content.OfString.Valid() || msg.OfAssistant.Content.OfString.Value != "" {
		t.Fatalf("expected empty assistant content, got %v", msg.OfAssistant.Content)
	}

	encoded, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshalling message: %v", err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatalf("decoding message: %v", err)
	}
	if wire["role"] != "assistant" {
		t.Errorf("expected role assistant, got %v", wire["role"])
	}
	if content, ok := wire["content"]; !ok || content != "" {
		t.Errorf("expected empty content to be present, got %v", encoded)
	}
}

func TestHandlePromptKeepsEmptyAssistantTurn(t *testing.T) {
	replies := []string{
		"data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"reasoning_content\":\"thinking\"}}]}\n\ndata: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"length\"}]}\n\ndata: [DONE]\n\n",
		"data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hello\"}}]}\n\ndata: [DONE]\n\n",
	}

	type wireMessage struct {
		Role    string  `json:"role"`
		Content *string `json:"content"`
	}
	var mu sync.Mutex
	var histories [][]wireMessage
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []wireMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decoding request: %v", err)
		}
		mu.Lock()
		histories = append(histories, request.Messages)
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		reply := replies[min(int(calls.Add(1))-1, len(replies)-1)]
		_, _ = fmt.Fprint(w, reply)
	}))
	defer server.Close()

	c := &chatClient{oaiClient: openai.NewClient(option.WithBaseURL(server.URL), option.WithMaxRetries(0))}
	params := openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{openai.SystemMessage("system")},
	}

	var err error
	params, err = c.handlePrompt(params, "first")
	if err != nil {
		t.Fatalf("first prompt: unexpected error: %v", err)
	}
	if got := len(params.Messages); got != 3 {
		t.Fatalf("after empty reply: expected system, user and assistant, got %d messages", got)
	}

	params, err = c.handlePrompt(params, "second")
	if err != nil {
		t.Fatalf("second prompt: unexpected error: %v", err)
	}
	if got := len(params.Messages); got != 5 {
		t.Fatalf("after content reply: expected 5 messages, got %d", got)
	}

	mu.Lock()
	defer mu.Unlock()
	want := [][]string{
		{"system", "user"},
		{"system", "user", "assistant", "user"},
	}
	if len(histories) != len(want) {
		t.Fatalf("expected %d requests, got %d", len(want), len(histories))
	}
	for i := range want {
		roles := make([]string, 0, len(histories[i]))
		for _, message := range histories[i] {
			roles = append(roles, message.Role)
		}
		if !slices.Equal(roles, want[i]) {
			t.Errorf("request %d: expected roles %v, got %v", i+1, want[i], roles)
		}
	}
	if len(histories[1]) > 2 {
		content := histories[1][2].Content
		if content == nil || *content != "" {
			t.Errorf("request 2: expected an empty assistant content, got %v", content)
		}
	}
}

func TestProcessStreamContent(t *testing.T) {
	msg, err := processTestStream("data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hello\"}}]}\n\ndata: [DONE]\n\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg == nil || msg.OfAssistant == nil || msg.OfAssistant.Content.OfString.Value != "Hello" {
		t.Fatalf("expected assistant message Hello, got %v", msg)
	}
}

type testReply struct {
	status  int
	headers map[string]string
	body    string
}

func serveReplies(t *testing.T, replies ...testReply) (string, *atomic.Int32) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply := replies[min(int(requests.Add(1)), len(replies))-1]
		for key, value := range reply.headers {
			w.Header().Set(key, value)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(reply.status)
		_, _ = fmt.Fprint(w, reply.body)
	}))
	t.Cleanup(server.Close)
	return server.URL, &requests
}

func TestWaitForServer(t *testing.T) {
	fallback := testReply{
		status:  http.StatusServiceUnavailable,
		headers: map[string]string{"X-Should-Retry": "false"},
		body:    `{"error":{"message":"No active engine is set.","type":"unavailable_error","param":null,"code":"` + fallbackserver.FailedPreconditionErrorCode + `"}}`,
	}
	loading := testReply{
		status: http.StatusServiceUnavailable,
		body:   `{"error":{"code":503,"message":"Loading model","type":"unavailable_error"}}`,
	}

	for name, wait := range map[string]struct {
		modelName string
		ready     string
		run       func(c *chatClient) error
	}{
		"lookup model name": {
			ready: `{"object":"list","data":[{"id":"example","object":"model"}]}`,
			run:   (*chatClient).lookupModelName,
		},
		"check server ready": {
			modelName: "example",
			ready:     `{"id":"1","object":"chat.completion","model":"example","choices":[]}`,
			run:       (*chatClient).checkServerReady,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			t.Run("fallback server", func(t *testing.T) {
				t.Parallel()
				url, requests := serveReplies(t, fallback)
				err := wait.run(ChatClient(url, wait.modelName, false))
				wantErr := "No active engine is set.\n\n" + SuggestServerLogs()
				if err == nil || err.Error() != wantErr {
					t.Fatalf("expected error %q, got %v", wantErr, err)
				}
				if got := requests.Load(); got != 1 {
					t.Fatalf("expected 1 request, got %d", got)
				}
			})

			t.Run("model loading", func(t *testing.T) {
				t.Parallel()
				url, _ := serveReplies(t, loading, loading, loading, testReply{status: http.StatusOK, body: wait.ready})
				c := ChatClient(url, wait.modelName, false)
				if err := wait.run(c); err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if c.modelName != "example" {
					t.Fatalf("expected model example, got %q", c.modelName)
				}
			})
		})
	}
}
