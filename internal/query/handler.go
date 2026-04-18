package query

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhengjianqiao/lab-x/internal/extract"
	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

type Handler struct {
	store     *store.Store
	embedder  *Embedder
	extractor *extract.Extractor
}

func NewHandler(s *store.Store, e *Embedder, ext *extract.Extractor) *Handler {
	return &Handler{store: s, embedder: e, extractor: ext}
}

// HandleQuery handles POST /api/query
func (h *Handler) HandleQuery(c *gin.Context) {
	start := time.Now()

	var req model.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()

	// Step 1: Embed query
	embedding, err := h.embedder.Embed(ctx, req.Query)
	if err != nil {
		slog.Error("embedding failed", "error", err)
		// Fallback: return empty result rather than failing
		c.JSON(http.StatusOK, model.QueryResponse{
			Answer:      "无法处理查询，请稍后重试。",
			Sources:     []model.SourceRef{},
			QueryTimeMs: time.Since(start).Milliseconds(),
		})
		return
	}

	// Step 2: Vector search top-20
	candidates, err := h.store.QueryByEmbedding(ctx, embedding, 20)
	if err != nil {
		slog.Error("vector search failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}

	if len(candidates) == 0 {
		c.JSON(http.StatusOK, model.QueryResponse{
			Answer:      "没有找到相关知识。请尝试上传相关文档后再查询。",
			Sources:     []model.SourceRef{},
			QueryTimeMs: time.Since(start).Milliseconds(),
		})
		return
	}

	// Step 3: Graph traversal 1-2 hops
	atomIDs := make([]string, len(candidates))
	for i, a := range candidates {
		atomIDs[i] = a.ID
	}
	expanded, err := h.store.TraverseGraph(ctx, atomIDs, 2)
	if err != nil {
		slog.Error("graph traversal failed", "error", err)
		// Continue with candidates only
		expanded = candidates
	} else {
		// Merge candidates + expanded, dedup
		seen := map[string]bool{}
		var allAtoms []*model.KnowledgeAtom
		for _, a := range candidates {
			if !seen[a.ID] {
				seen[a.ID] = true
				allAtoms = append(allAtoms, a)
			}
		}
		for _, a := range expanded {
			if !seen[a.ID] {
				seen[a.ID] = true
				allAtoms = append(allAtoms, a)
			}
		}
		expanded = allAtoms
	}

	// Step 4-5: Score and take top-10
	scored := ScoreAtoms(expanded)
	if len(scored) > 10 {
		scored = scored[:10]
	}

	// Step 6: LLM synthesis
	answer, err := h.extractor.SynthesizeAnswer(ctx, scored, req.Query)
	if err != nil {
		slog.Error("synthesis failed, using fallback", "error", err)
		// Fallback: return raw top-k results
		answer = buildFallbackAnswer(scored)
	}

	// Build knowledge card from top atoms
	card := BuildKnowledgeCard(scored, 0)

	// Build sources
	sources := make([]model.SourceRef, 0, len(scored))
	for _, a := range scored {
		sources = append(sources, model.SourceRef{
			URL:       a.SourceURL,
			Text:      a.SourceText,
			Relevance: a.Confidence,
		})
	}

	c.JSON(http.StatusOK, model.QueryResponse{
		Answer:      answer,
		Card:        card,
		Sources:     sources,
		QueryTimeMs: time.Since(start).Milliseconds(),
	})
}

func buildFallbackAnswer(atoms []*model.KnowledgeAtom) string {
	if len(atoms) == 0 {
		return "没有找到相关知识。"
	}
	result := "找到以下相关信息：\n"
	for i, a := range atoms {
		if i >= 5 {
			break
		}
		result += "- " + a.Subject + " " + a.Predicate + " " + a.Object + "\n"
	}
	return result
}
