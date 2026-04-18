package query

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

type Embedder struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewEmbedder(apiKey string) *Embedder {
	return &Embedder{
		apiKey:     apiKey,
		model:      "BAAI/bge-large-zh-v1.5",
		baseURL:    "https://api.siliconflow.cn/v1",
		httpClient: &http.Client{},
	}
}

type embeddingRequest struct {
	Model string   `json:"model"`
	Input string   `json:"input"`
}

type embeddingResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed converts text to a vector using SiliconFlow API.
func (e *Embedder) Embed(ctx context.Context, text string) ([]float32, error) {
	reqBody := embeddingRequest{
		Model: e.model,
		Input: text,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create embedding request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding API call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("embedding API returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode embedding response: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return result.Data[0].Embedding, nil
}

// ScoreAtoms scores and ranks atoms by recency * confidence.
// score = confidence * (1 / (1 + age_days / 30))
func ScoreAtoms(atoms []*model.KnowledgeAtom) []*model.KnowledgeAtom {
	// For now, sort by confidence descending (recency scoring added when needed)
	// TODO: implement full recency * confidence scoring
	sorted := make([]*model.KnowledgeAtom, len(atoms))
	copy(sorted, atoms)
	// Simple sort by confidence for MVP
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Confidence > sorted[i].Confidence {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}

// BuildKnowledgeCard constructs a knowledge card from atoms for a given subject.
func BuildKnowledgeCard(atoms []*model.KnowledgeAtom, updateCount int) *model.KnowledgeCard {
	if len(atoms) == 0 {
		return nil
	}

	card := &model.KnowledgeCard{
		Name:          atoms[0].Subject,
		Type:          atoms[0].SubjectType,
		Dependencies:  []string{},
		Endpoints:     []string{},
		Confidence:    atoms[0].Confidence,
		SourceURL:     atoms[0].SourceURL,
		LastUpdated:   atoms[0].ExtractedAt.Format("2006-01-02T15:04:05Z"),
		UpdatesLast7d: updateCount,
	}

	seen := map[string]bool{}
	for _, a := range atoms {
		switch a.Predicate {
		case "provides_endpoint":
			if !seen[a.Object] {
				card.Endpoints = append(card.Endpoints, a.Object)
				seen[a.Object] = true
			}
		case "depends_on":
			if !seen[a.Object] {
				card.Dependencies = append(card.Dependencies, a.Object)
				seen[a.Object] = true
			}
		case "owned_by":
			card.Owner = a.Object
		}
	}

	return card
}
