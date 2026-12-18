package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestThinkingCanBeDisabledPerRequest(t *testing.T) {
	var seen []map[string]json.RawMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		seen = append(seen, body)
		io.WriteString(w, `{"model":"test-chat","choices":[{"message":{"content":"fixture"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	req := ChatRequest{Messages: []Message{{Role: "user", Content: "fixture"}}, MaxTokens: 20}
	disabled := testModel(t, server, func(c *ModelConfig) { c.DisableThinking = true })
	if _, err := disabled.Chat(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	enabled := testModel(t, server, nil)
	if _, err := enabled.Chat(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if string(seen[0]["enable_thinking"]) != "false" || string(seen[0]["thinking"]) != `{"type":"disabled"}` {
		t.Fatalf("thinking was not disabled: %v", seen[0])
	}
	if _, ok := seen[1]["enable_thinking"]; ok {
		t.Fatalf("thinking option sent when not configured: %v", seen[1])
	}
	if _, ok := seen[1]["thinking"]; ok {
		t.Fatalf("thinking option sent when not configured: %v", seen[1])
	}
}

func TestChatTimeoutScalesWithOutputBudget(t *testing.T) {
	base := 90 * time.Second
	if got := chatTimeout(base, 0); got != base {
		t.Fatalf("zero max tokens: %v", got)
	}
	if got := chatTimeout(base, 1800); got != base+45*time.Second {
		t.Fatalf("1800 tokens: %v", got)
	}
	if got := chatTimeout(base, 65536); got != base+5*time.Minute {
		t.Fatalf("large output was not capped: %v", got)
	}
	if got := chatTimeout(9*time.Minute, 65536); got != 10*time.Minute {
		t.Fatalf("total timeout was not capped: %v", got)
	}
}

func TestDynamicTimeoutAllowsLargeOutputToOutliveBaseTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(120 * time.Millisecond)
		io.WriteString(w, `{"model":"test-chat","choices":[{"message":{"content":"fixture"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	model := testModel(t, server, func(c *ModelConfig) { c.Timeout = 40 * time.Millisecond })
	// Small output keeps the short base timeout and times out.
	_, err := model.Chat(context.Background(), ChatRequest{Messages: []Message{{Role: "user", Content: "x"}}, MaxTokens: 1})
	var pe *Error
	if !errors.As(err, &pe) || pe.Code != "TIMEOUT" {
		t.Fatalf("small-output request did not hit base timeout: %v", err)
	}
	// Larger output budget extends the deadline beyond the base timeout.
	if _, err = model.Chat(context.Background(), ChatRequest{Messages: []Message{{Role: "user", Content: "x"}}, MaxTokens: 2000}); err != nil {
		t.Fatalf("dynamic timeout did not apply: %v", err)
	}
}
