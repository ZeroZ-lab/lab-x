package query

import (
	"testing"
	"time"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

func TestDocumentResponseWarnings_FlagsStaleDocuments(t *testing.T) {
	docs := []*model.Document{
		{ID: "fresh", Status: "published", UploadedAt: time.Now().Add(-2 * time.Hour)},
		{ID: "stale", Status: "published", UploadedAt: time.Now().Add(-120 * 24 * time.Hour)},
	}

	warnings := documentResponseWarnings(docs)
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d", len(warnings))
	}
}

func TestBuildDocumentModeResponse_EmptyContract(t *testing.T) {
	resp := buildDocumentModeResponse(nil, 42)

	if resp.Mode != "document" {
		t.Fatalf("expected document mode, got %s", resp.Mode)
	}
	if resp.Answer == "" {
		t.Fatal("expected empty-state answer")
	}
	if resp.Degraded {
		t.Fatal("did not expect degraded for empty response")
	}
}

func TestRelationResponseWarnings_CapturesAllDegradedPaths(t *testing.T) {
	degraded, warnings := relationResponseWarnings(false, 2, 1)

	if !degraded {
		t.Fatal("expected degraded=true")
	}
	if len(warnings) != 3 {
		t.Fatalf("expected 3 warnings, got %d", len(warnings))
	}
}

func TestBuildRelationModeResponse_Contract(t *testing.T) {
	resp := buildRelationModeResponse(
		"answer",
		&model.KnowledgeCard{Name: "Svc"},
		[]model.SourceRef{{URL: "a.md", Text: "src", Relevance: 0.8}},
		false,
		1,
		0,
		88,
	)

	if resp.Mode != "relation" {
		t.Fatalf("expected relation mode, got %s", resp.Mode)
	}
	if !resp.Degraded {
		t.Fatal("expected degraded relation response")
	}
	if len(resp.Warnings) != 2 {
		t.Fatalf("expected 2 warnings, got %d", len(resp.Warnings))
	}
}
