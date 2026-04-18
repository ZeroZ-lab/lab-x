package query

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbed_Success(t *testing.T) {
	dims := 1024
	data := make([]float32, dims)
	for i := range data {
		data[i] = float32(i) / float32(dims)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/embeddings" {
			t.Errorf("expected /embeddings, got %s", r.URL.Path)
		}

		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("failed to decode: %v", err)
		}
		if req["model"] != "BAAI/bge-large-zh-v1.5" {
			t.Errorf("wrong model: %v", req["model"])
		}
		if req["input"] != "test query" {
			t.Errorf("wrong input: %v", req["input"])
		}

		resp := map[string]any{
			"data": []map[string]any{
				{"embedding": data},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	e := &Embedder{
		apiKey:     "test",
		model:      "BAAI/bge-large-zh-v1.5",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	vec, err := e.Embed(t.Context(), "test query")
	if err != nil {
		t.Fatalf("Embed failed: %v", err)
	}
	if len(vec) != dims {
		t.Errorf("expected %d dims, got %d", dims, len(vec))
	}
}

func TestEmbed_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte(`{"error":"rate limited"}`))
	}))
	defer server.Close()

	e := &Embedder{
		apiKey:     "test",
		model:      "BAAI/bge-large-zh-v1.5",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := e.Embed(t.Context(), "test")
	if err == nil {
		t.Fatal("expected error from 429")
	}
}

func TestEmbed_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	}))
	defer server.Close()

	e := &Embedder{
		apiKey:     "test",
		model:      "BAAI/bge-large-zh-v1.5",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := e.Embed(t.Context(), "test")
	if err == nil {
		t.Fatal("expected error from empty data")
	}
}

func TestNewEmbedder(t *testing.T) {
	e := NewEmbedder("mykey")
	if e.model != "BAAI/bge-large-zh-v1.5" {
		t.Errorf("expected BAAI/bge-large-zh-v1.5, got %s", e.model)
	}
	if e.apiKey != "mykey" {
		t.Errorf("expected mykey, got %s", e.apiKey)
	}
	if e.baseURL != "https://api.siliconflow.cn/v1" {
		t.Errorf("expected default baseURL, got %s", e.baseURL)
	}
}
