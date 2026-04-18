package extract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

type Extractor struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewExtractor(apiKey string, model string) *Extractor {
	if model == "" {
		model = "deepseek-ai/DeepSeek-V3.2"
	}
	return &Extractor{
		apiKey:     apiKey,
		model:      model,
		baseURL:    "https://api.siliconflow.cn/v1",
		httpClient: &http.Client{},
	}
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	MaxTokens int          `json:"max_tokens"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (e *Extractor) callLLM(ctx context.Context, systemPrompt, userPrompt string, maxTokens int) (string, error) {
	reqBody := chatRequest{
		Model: e.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens: maxTokens,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM API call: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("LLM API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result chatResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return result.Choices[0].Message.Content, nil
}

// ExtractAtoms extracts knowledge atoms from document text.
func (e *Extractor) ExtractAtoms(ctx context.Context, text string, sourceURL string) ([]model.ExtractedAtom, error) {
	userMsg := fmt.Sprintf("来源: %s\n\n%s", sourceURL, text)

	content, err := e.callLLM(ctx, extractionPrompt, userMsg, 4096)
	if err != nil {
		return nil, err
	}

	// Strip markdown code fences if present
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		if idx := strings.Index(content[3:], "\n"); idx >= 0 {
			content = content[3+idx+1:]
		}
		if idx := strings.LastIndex(content, "```"); idx >= 0 {
			content = content[:idx]
		}
		content = strings.TrimSpace(content)
	}

	var atoms []model.ExtractedAtom
	if err := json.Unmarshal([]byte(content), &atoms); err != nil {
		slog.Error("failed to parse extraction output", "error", err, "raw", content[:min(len(content), 500)])
		return nil, fmt.Errorf("parse extraction output: %w", err)
	}

	for i := range atoms {
		if atoms[i].SourceText == "" {
			atoms[i].SourceText = truncate(atoms[i].Subject+" "+atoms[i].Predicate+" "+atoms[i].Object, 200)
		}
	}

	slog.Info("extracted atoms", "count", len(atoms), "source", sourceURL)
	return atoms, nil
}

// SynthesizeAnswer generates an answer from knowledge atoms using LLM.
func (e *Extractor) SynthesizeAnswer(ctx context.Context, atoms []*model.KnowledgeAtom, query string) (string, error) {
	var knowledgeText string
	for i, a := range atoms {
		knowledgeText += fmt.Sprintf("%d. [%s:%s] %s %s %s (confidence: %.2f, source: %s)\n",
			i+1, a.SubjectType, a.Subject, a.Predicate, a.Object,
			a.SourceURL, a.Confidence, a.SourceURL)
	}

	prompt := fmt.Sprintf(synthesisPrompt, knowledgeText, query)
	return e.callLLM(ctx, "", prompt, 2048)
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
