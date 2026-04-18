package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zhengjianqiao/lab-x/internal/extract"
	"github.com/zhengjianqiao/lab-x/internal/model"
	"github.com/zhengjianqiao/lab-x/internal/permission"
	"github.com/zhengjianqiao/lab-x/internal/query"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

type Handler struct {
	store     *store.Store
	extractor *extract.Extractor
	embedder  *query.Embedder
	semaphore chan struct{}
}

func NewHandler(s *store.Store, ext *extract.Extractor, emb *query.Embedder) *Handler {
	return &Handler{
		store:     s,
		extractor: ext,
		embedder:  emb,
		semaphore: make(chan struct{}, 3),
	}
}

// HandleUpload handles POST /api/upload
func (h *Handler) HandleUpload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供文件 (form field: file)"})
		return
	}
	defer file.Close()

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".md" && ext != ".txt" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 .md 和 .txt 文件"})
		return
	}

	// Read file content
	content := make([]byte, 10*1024*1024) // 10MB max
	n, err := file.Read(content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取文件失败"})
		return
	}
	content = content[:n]

	if n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件为空"})
		return
	}

	// Compute content hash
	hash := sha256.Sum256(content)
	contentHash := hex.EncodeToString(hash[:])

	// Get team from context
	team := permission.GetTeam(c)

	// Extract title from filename
	title := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))

	// Create upload task
	task, err := h.store.CreateUploadTask(c.Request.Context(), header.Filename)
	if err != nil {
		slog.Error("create upload task failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败"})
		return
	}

	// Start async extraction (document creation + atom extraction)
	text := string(content)
	go h.processExtraction(task.ID, text, header.Filename, title, contentHash, team)

	c.JSON(http.StatusAccepted, gin.H{
		"task_id": task.ID,
		"status":  "processing",
		"message": "文件已上传，正在创建文档并提取知识原子...",
	})
}

// HandleGetTask handles GET /api/tasks/:id
func (h *Handler) HandleGetTask(c *gin.Context) {
	taskID := c.Param("id")
	task, err := h.store.GetUploadTask(c.Request.Context(), taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}
	c.JSON(http.StatusOK, task)
}

// HandleListPending handles GET /api/atoms/pending
func (h *Handler) HandleListPending(c *gin.Context) {
	atoms, err := h.store.GetPendingAtoms(c.Request.Context(), 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}
	if atoms == nil {
		atoms = []*model.KnowledgeAtom{}
	}
	c.JSON(http.StatusOK, gin.H{"atoms": atoms})
}

// HandleValidateAtom handles PUT /api/atoms/:id/validate
func (h *Handler) HandleValidateAtom(c *gin.Context) {
	atomID := c.Param("id")
	if err := h.store.ValidateAtom(c.Request.Context(), atomID, "user"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "validated"})
}

// processExtraction runs in a goroutine to create document and extract atoms.
func (h *Handler) processExtraction(taskID string, text string, filename string, title string, contentHash string, team string) {
	ctx := context.Background()

	// Acquire semaphore
	h.semaphore <- struct{}{}
	defer func() { <-h.semaphore }()

	// Update status to extracting
	_ = h.store.UpdateUploadTask(ctx, taskID, "extracting", 0, "")

	// Step 1: Create document (with embedding computed async)
	embedText := title + "\n" + truncateString(text, 512)
	docEmbedding, err := h.embedder.Embed(ctx, embedText)
	if err != nil {
		slog.Error("document embedding failed", "task_id", taskID, "error", err)
		_ = h.store.UpdateUploadTask(ctx, taskID, "failed", 0, "文档嵌入失败")
		return
	}

	doc := newUploadedDocument(title, filename, text, contentHash, team)

	doc, err = h.store.CreateDocument(ctx, doc, docEmbedding)
	if err != nil {
		slog.Error("create document failed", "task_id", taskID, "error", err)
		_ = h.store.UpdateUploadTask(ctx, taskID, "failed", 0, "创建文档失败")
		return
	}

	// Step 2: Extract atoms from document
	atoms, err := h.extractor.ExtractAtoms(ctx, text, "upload://"+filename)
	if err != nil {
		slog.Error("extraction failed", "task_id", taskID, "error", err)
		_ = h.store.UpdateUploadTask(ctx, taskID, "failed", 0, err.Error())
		return
	}

	// Step 3: Store each atom with embedding, linked to document
	count := 0
	skippedAtoms := 0
	for _, ea := range atoms {
		if ea.Confidence < 0.5 {
			skippedAtoms++
			continue
		}

		embedText := ea.Subject + " " + ea.Predicate + " " + ea.Object
		if len(ea.Aliases) > 0 {
			embedText += " " + strings.Join(ea.Aliases, " ")
		}

		embedding, err := h.embedder.Embed(ctx, embedText)
		if err != nil {
			slog.Error("embedding failed for atom", "subject", ea.Subject, "error", err)
			skippedAtoms++
			continue
		}

		atom := &model.KnowledgeAtom{
			DocumentID:  doc.ID,
			Subject:     ea.Subject,
			SubjectType: ea.SubjectType,
			Predicate:   ea.Predicate,
			Object:      ea.Object,
			SourceURL:   "upload://" + filename,
			SourceText:  ea.SourceText,
			Confidence:  ea.Confidence,
			Aliases:     ea.Aliases,
		}

		if _, err := h.store.CreateAtom(ctx, atom, embedding, "system"); err != nil {
			slog.Error("store atom failed", "subject", ea.Subject, "error", err)
			skippedAtoms++
			continue
		}
		count++
	}

	// Step 4: Publish document now that atoms are extracted
	_ = h.store.PublishDocument(ctx, doc.ID)

	warning := buildUploadCompletionWarning(count, skippedAtoms)
	_ = h.store.UpdateUploadTask(ctx, taskID, "completed", count, warning)
	slog.Info("extraction completed", "task_id", taskID, "document_id", doc.ID, "atoms_stored", count)
}

// truncateString truncates a string to at most n runes.
func truncateString(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
