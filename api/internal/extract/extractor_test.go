package extract

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

func TestExtractAtoms_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("failed to decode request: %v", err)
		}
		if req.Model != "deepseek-ai/DeepSeek-V3.2" {
			t.Errorf("expected model deepseek-ai/DeepSeek-V3.2, got %s", req.Model)
		}
		if len(req.Messages) != 2 {
			t.Errorf("expected 2 messages, got %d", len(req.Messages))
		}

		atoms := []model.ExtractedAtom{
			{Subject: "TestService", SubjectType: "service", Predicate: "depends_on", Object: "DB", Confidence: 0.9, Aliases: []string{"TS"}},
		}
		content, _ := json.Marshal(atoms)
		resp := chatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: string(content)}}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	e := &Extractor{
		apiKey:     "test-key",
		model:      "deepseek-ai/DeepSeek-V3.2",
		baseURL:    server.URL,
		httpClient: &http.Client{},
	}

	atoms, err := e.ExtractAtoms(t.Context(), "# TestService\n\n一些测试文本", "test.md")
	if err != nil {
		t.Fatalf("ExtractAtoms failed: %v", err)
	}
	if len(atoms) != 1 {
		t.Fatalf("expected 1 atom, got %d", len(atoms))
	}
	if atoms[0].Subject != "TestService" {
		t.Errorf("expected subject TestService, got %s", atoms[0].Subject)
	}
	if atoms[0].Confidence != 0.9 {
		t.Errorf("expected confidence 0.9, got %f", atoms[0].Confidence)
	}
}

func TestExtractAtoms_APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer server.Close()

	e := &Extractor{
		apiKey:     "test-key",
		model:      "deepseek-ai/DeepSeek-V3.2",
		baseURL:    server.URL,
		httpClient: &http.Client{},
	}

	_, err := e.ExtractAtoms(t.Context(), "test content", "test.md")
	if err == nil {
		t.Fatal("expected error from 500 response")
	}
}

func TestExtractAtoms_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := chatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: "not valid json"}}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	e := &Extractor{
		apiKey:     "test-key",
		model:      "deepseek-ai/DeepSeek-V3.2",
		baseURL:    server.URL,
		httpClient: &http.Client{},
	}

	_, err := e.ExtractAtoms(t.Context(), "test content", "test.md")
	if err == nil {
		t.Fatal("expected error from invalid JSON response")
	}
}

func TestExtractAtoms_CodeFence(t *testing.T) {
	atoms := []model.ExtractedAtom{
		{Subject: "Svc", SubjectType: "service", Predicate: "has", Object: "API", Confidence: 0.8},
	}
	raw, _ := json.Marshal(atoms)
	fenced := "```json\n" + string(raw) + "\n```"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := chatResponse{
			Choices: []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			}{{Message: struct {
				Content string `json:"content"`
			}{Content: fenced}}},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	e := &Extractor{
		apiKey:     "test-key",
		model:      "deepseek-ai/DeepSeek-V3.2",
		baseURL:    server.URL,
		httpClient: &http.Client{},
	}

	result, err := e.ExtractAtoms(t.Context(), "test", "test.md")
	if err != nil {
		t.Fatalf("expected success with code-fenced JSON, got: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 atom, got %d", len(result))
	}
}

func TestNewExtractor_DefaultModel(t *testing.T) {
	e := NewExtractor("key", "")
	if e.model != "deepseek-ai/DeepSeek-V3.2" {
		t.Errorf("expected default model, got %s", e.model)
	}
}
