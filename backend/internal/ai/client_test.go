package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGenerateSendsPromptAndReturnsResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var payload struct {
			Model  string `json:"model"`
			Prompt string `json:"prompt"`
			Stream bool   `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Model != "test-model" || payload.Prompt != "review this resume" || payload.Stream {
			t.Fatalf("unexpected payload: %+v", payload)
		}
		_, _ = w.Write([]byte(`{"response":"  Helpful feedback  "}`))
	}))
	defer server.Close()

	got, err := NewClient(server.URL, "test-model").Generate(context.Background(), "review this resume")
	if err != nil {
		t.Fatal(err)
	}
	if got != "Helpful feedback" {
		t.Fatalf("Generate() = %q, want trimmed response", got)
	}
}

func TestGenerateReportsOllamaErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, err := NewClient(server.URL, "test-model").Generate(context.Background(), "prompt"); err == nil {
		t.Fatal("Generate() returned nil error for failed Ollama response")
	}
}
