package query

import (
	"testing"

	"github.com/zhengjianqiao/lab-x/internal/model"
)

func TestBuildKnowledgeCard(t *testing.T) {
	atoms := []*model.KnowledgeAtom{
		{Subject: "SvcA", SubjectType: "service", Predicate: "depends_on", Object: "SvcB", Confidence: 0.9, SourceURL: "doc.md"},
		{Subject: "SvcA", Predicate: "provides_endpoint", Object: "GET /api/v1/test", Confidence: 0.8},
		{Subject: "SvcA", SubjectType: "service", Predicate: "owned_by", Object: "Team X", Confidence: 0.7},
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
	if len(card.Endpoints) == 0 {
		t.Error("expected endpoints")
	}
}

func TestBuildKnowledgeCard_AllPredicates(t *testing.T) {
	atoms := []*model.KnowledgeAtom{
		{Subject: "SvcA", SubjectType: "service", Predicate: "implements", Object: "APIv2", Confidence: 0.9},
		{Subject: "SvcA", SubjectType: "service", Predicate: "calls", Object: "SvcB", Confidence: 0.8},
		{Subject: "SvcA", SubjectType: "service", Predicate: "uses_data_from", Object: "DB", Confidence: 0.7},
		{Subject: "SvcA", SubjectType: "service", Predicate: "manages", Object: "Queue", Confidence: 0.6},
		{Subject: "SvcA", SubjectType: "service", Predicate: "member_of", Object: "Platform", Confidence: 0.5},
	}

	card := BuildKnowledgeCard(atoms, 0)
	if card == nil {
		t.Fatal("expected non-nil card")
	}
	// implements -> Endpoints
	if len(card.Endpoints) != 1 || card.Endpoints[0] != "APIv2" {
		t.Errorf("expected endpoint APIv2, got %v", card.Endpoints)
	}
	// calls, uses_data_from, manages, member_of -> Dependencies
	if len(card.Dependencies) != 4 {
		t.Errorf("expected 4 dependencies, got %d: %v", len(card.Dependencies), card.Dependencies)
	}
}
