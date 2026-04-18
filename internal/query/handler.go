package query

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhengjianqiao/lab-x/internal/extract"
	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/permission"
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
	team := permission.GetTeam(c)

	var req model.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Normalize mode
	mode := req.Mode
	if mode != "document" && mode != "relation" {
		mode = "relation"
	}

	ctx := context.Background()

	// Step 1: Embed query
	embedding, err := h.embedder.Embed(ctx, req.Query)
	if err != nil {
		slog.Error("embedding failed", "error", err)
		c.JSON(http.StatusOK, model.QueryResponse{
			Answer:      "无法处理查询，请稍后重试。",
			Sources:     []model.SourceRef{},
			QueryTimeMs: time.Since(start).Milliseconds(),
		})
		return
	}

	if mode == "document" {
		h.handleDocumentQuery(c, ctx, embedding, team, start)
		return
	}
	h.handleRelationQuery(c, ctx, embedding, team, req.Query, start)
}

func (h *Handler) handleDocumentQuery(c *gin.Context, ctx context.Context, embedding []float32, team string, start time.Time) {
	// Document-first: search documents table
	docs, err := h.store.QueryDocuments(ctx, embedding, team, 5)
	if err != nil {
		slog.Error("document search failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}

	if len(docs) == 0 {
		c.JSON(http.StatusOK, model.QueryResponse{
			Answer:      "没有找到相关文档。",
			Sources:     []model.SourceRef{},
			QueryTimeMs: time.Since(start).Milliseconds(),
		})
		return
	}

	// Build response with documents
	c.JSON(http.StatusOK, model.QueryResponse{
		Documents:   docs,
		QueryTimeMs: time.Since(start).Milliseconds(),
	})
}

func (h *Handler) handleRelationQuery(c *gin.Context, ctx context.Context, embedding []float32, team string, query string, start time.Time) {
	// Step 2: Vector search top-20
	candidates, err := h.store.QueryByEmbedding(ctx, embedding, team, 20)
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
	expanded, err := h.store.TraverseGraph(ctx, atomIDs, team, 2)
	if err != nil {
		slog.Error("graph traversal failed", "error", err)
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
	answer, err := h.extractor.SynthesizeAnswer(ctx, scored, query)
	if err != nil {
		slog.Error("synthesis failed, using fallback", "error", err)
		answer = buildFallbackAnswer(scored)
	}

	// Build knowledge card from top atoms
	card := BuildKnowledgeCard(scored, 0)

	// Build sources with document metadata
	sources := make([]model.SourceRef, 0, len(scored))
	docsCache := map[string]*model.Document{}
	for _, a := range scored {
		var docRef *model.DocumentRef
		if a.DocumentID != "" {
			if doc, ok := docsCache[a.DocumentID]; ok {
				docRef = &model.DocumentRef{
					ID:           doc.ID,
					Title:        doc.Title,
					Version:      doc.Version,
					Authority:    doc.Authority,
					Status:       doc.Status,
					StaleWarning: store.IsStale(doc, 90*24*time.Hour),
				}
			} else {
				doc, err := h.store.GetDocument(ctx, a.DocumentID)
				if err == nil {
					docsCache[a.DocumentID] = doc
					docRef = &model.DocumentRef{
						ID:           doc.ID,
						Title:        doc.Title,
						Version:      doc.Version,
						Authority:    doc.Authority,
						Status:       doc.Status,
						StaleWarning: store.IsStale(doc, 90*24*time.Hour),
					}
				}
			}
		}
		sources = append(sources, model.SourceRef{
			URL:       a.SourceURL,
			Text:      a.SourceText,
			Relevance: a.Confidence,
			Document:  docRef,
		})
	}

	c.JSON(http.StatusOK, model.QueryResponse{
		Answer:      answer,
		Card:        card,
		Sources:     sources,
		QueryTimeMs: time.Since(start).Milliseconds(),
	})
}

// HandleListDocuments handles GET /api/documents
func (h *Handler) HandleListDocuments(c *gin.Context) {
	team := permission.GetTeam(c)
	docs, err := h.store.ListDocuments(c.Request.Context(), team, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	if docs == nil {
		docs = []*model.Document{}
	}
	c.JSON(http.StatusOK, gin.H{"documents": docs})
}

// HandleGetDocument handles GET /api/documents/:id
func (h *Handler) HandleGetDocument(c *gin.Context) {
	docID := c.Param("id")
	team := permission.GetTeam(c)

	doc, err := h.store.GetDocument(c.Request.Context(), docID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文档不存在"})
		return
	}

	// Permission check
	if doc.AccessLevel != "public" && doc.OwnerTeam != team {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问该文档"})
		return
	}

	// Get associated atoms
	atoms, err := h.store.GetDocumentAtoms(c.Request.Context(), docID, 100)
	if err != nil {
		atoms = []*model.KnowledgeAtom{}
	}
	if atoms == nil {
		atoms = []*model.KnowledgeAtom{}
	}

	c.JSON(http.StatusOK, gin.H{
		"document": doc,
		"atoms":    atoms,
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

// hashKey computes SHA-256 hex of an API key.
func hashKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return fmt.Sprintf("%x", h)
}

// extractKey gets API key from header, query, or bearer token.
func extractKey(c *gin.Context) string {
	if key := c.GetHeader("X-API-Key"); key != "" {
		return key
	}
	if key := c.Query("api_key"); key != "" {
		return key
	}
	auth := c.GetHeader("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}
