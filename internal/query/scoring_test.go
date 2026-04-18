package query

import (
	"testing"
	"time"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

func TestScoreAtoms_SortByConfidence(t *testing.T) {
	atoms := []*model.KnowledgeAtom{
		{ID: "1", Subject: "A", Confidence: 0.5, ExtractedAt: time.Now()},
		{ID: "2", Subject: "B", Confidence: 0.9, ExtractedAt: time.Now()},
		{ID: "3", Subject: "C", Confidence: 0.7, ExtractedAt: time.Now()},
	}

	scored := ScoreAtoms(atoms)
	if scored[0].ID != "2" {
		t.Errorf("expected highest confidence first, got %s", scored[0].ID)
	}
	if scored[1].ID != "3" {
		t.Errorf("expected second highest next, got %s", scored[1].ID)
	}
	if scored[2].ID != "1" {
		t.Errorf("expected lowest last, got %s", scored[2].ID)
	}
}

func TestScoreAtoms_Empty(t *testing.T) {
	scored := ScoreAtoms(nil)
	if len(scored) != 0 {
		t.Errorf("expected empty, got %d", len(scored))
	}
}

func TestBuildKnowledgeCard(t *testing.T) {
	atoms := []*model.KnowledgeAtom{
		{Subject: "SvcA", SubjectType: "service", Predicate: "depends_on", Object: "SvcB", Confidence: 0.9, SourceURL: "doc.md"},
		{Subject: "SvcA", Predicate: "has_endpoint", Object: "GET /api/v1/test", Confidence: 0.8},
		{Subject: "SvcB", SubjectType: "service", Predicate: "owned_by", Object: "Team X", Confidence: 0.7},
	}

	card := BuildKnowledgeCard(atoms, 2)
	if card.Name != "SvcA" {
		t.Errorf("expected name SvcA, got %s", card.Name)
	}
	if card.Type != "service" {
		t.Errorf("expected type service, got %s", card.Type)
	}
	if card.Confidence < 0.8 {
		t.Errorf("expected confidence >= 0.8, got %f", card.Confidence)
	}
	if len(card.Dependencies) == 0 {
		t.Error("expected dependencies")
	}
}
