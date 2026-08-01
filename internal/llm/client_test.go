package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func Test_Chat_returns_content_from_upstream(t *testing.T) {
	// Given — fake OpenAI-compatible upstream
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %q, want /chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want Bearer test-key", got)
		}
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if len(req.Messages) != 2 {
			t.Errorf("messages = %d, want 2", len(req.Messages))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"boa dica"}}]}`))
	}))
	defer srv.Close()

	client := New(srv.URL, "test-key", "m1", 5*time.Second)

	// When
	got, err := client.Chat(context.Background(), "sys", "user", 0)
	// Then
	if err != nil {
		t.Fatalf("Chat() error = %v", err)
	}
	if got != "boa dica" {
		t.Errorf("content = %q, want boa dica", got)
	}
}

func Test_Chat_retries_on_500_then_succeeds(t *testing.T) {
	// Given — first call 500, second call 200
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"boom"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"recuperado"}}]}`))
	}))
	defer srv.Close()

	client := New(srv.URL, "k", "m1", 5*time.Second)

	// When
	got, err := client.Chat(context.Background(), "sys", "user", 1)
	// Then
	if err != nil {
		t.Fatalf("Chat() error = %v", err)
	}
	if got != "recuperado" {
		t.Errorf("content = %q, want recuperado", got)
	}
	if calls.Load() != 2 {
		t.Errorf("calls = %d, want 2", calls.Load())
	}
}

func Test_Chat_returns_error_after_exhausting_retries(t *testing.T) {
	// Given — always 429
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer srv.Close()

	client := New(srv.URL, "k", "m1", 5*time.Second)

	// When
	_, err := client.Chat(context.Background(), "sys", "user", 1)

	// Then
	if err == nil {
		t.Fatal("Chat() error = nil, want error")
	}
	var up *ErrUpstream
	if !errors.As(err, &up) {
		t.Fatalf("erro não é *ErrUpstream: %v", err)
	}
	if up.Status != http.StatusTooManyRequests {
		t.Errorf("Status = %d, want 429", up.Status)
	}
}

func Test_Chat_empty_choices_returns_error(t *testing.T) {
	// Given
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[]}`))
	}))
	defer srv.Close()

	client := New(srv.URL, "k", "m1", 5*time.Second)

	// When
	_, err := client.Chat(context.Background(), "sys", "user", 0)

	// Then
	if err == nil {
		t.Fatal("Chat() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "empty choices") {
		t.Errorf("error = %q, want mention of empty choices", err.Error())
	}
}
