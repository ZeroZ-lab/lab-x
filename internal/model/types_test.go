package model

import "testing"

func TestQueryRequest_Validation(t *testing.T) {
	req := QueryRequest{Query: "test query"}
	if req.Query != "test query" {
		t.Errorf("expected test query, got %s", req.Query)
	}
}

func TestQueryResponse_Fields(t *testing.T) {
	resp := QueryResponse{
		Answer:      "test answer",
		Card:        &KnowledgeCard{Name: "Svc", Type: "service"},
		Sources:     []SourceRef{{URL: "test.md", Text: "some text", Relevance: 0.9}},
		QueryTimeMs: 150,
	}
	if resp.Answer != "test answer" {
		t.Errorf("expected test answer, got %s", resp.Answer)
	}
	if resp.Card.Name != "Svc" {
		t.Errorf("expected Svc, got %s", resp.Card.Name)
	}
	if len(resp.Sources) != 1 {
		t.Errorf("expected 1 source, got %d", len(resp.Sources))
	}
	if resp.QueryTimeMs != 150 {
		t.Errorf("expected 150ms, got %d", resp.QueryTimeMs)
	}
}

func TestKnowledgeCard_Dependencies(t *testing.T) {
	card := &KnowledgeCard{
		Name:         "OrderService",
		Type:         "service",
		Dependencies: []string{"PaymentService", "InventoryService"},
		Endpoints:    []string{"GET /orders", "POST /orders"},
	}
	if len(card.Dependencies) != 2 {
		t.Errorf("expected 2 deps, got %d", len(card.Dependencies))
	}
	if card.Dependencies[0] != "PaymentService" {
		t.Errorf("expected PaymentService, got %s", card.Dependencies[0])
	}
}

func TestUploadTask_Status(t *testing.T) {
	task := UploadTask{
		ID:             "abc-123",
		Filename:       "test.md",
		Status:         "completed",
		AtomsExtracted: 5,
	}
	if task.Status != "completed" {
		t.Errorf("expected completed, got %s", task.Status)
	}
	if task.AtomsExtracted != 5 {
		t.Errorf("expected 5, got %d", task.AtomsExtracted)
	}
}

func TestExtractedAtom_Fields(t *testing.T) {
	atom := ExtractedAtom{
		Subject:     "TestService",
		SubjectType: "service",
		Predicate:   "depends_on",
		Object:      "DB",
		Confidence:  0.95,
		Aliases:     []string{"TS"},
	}
	if atom.Confidence != 0.95 {
		t.Errorf("expected 0.95, got %f", atom.Confidence)
	}
	if len(atom.Aliases) != 1 || atom.Aliases[0] != "TS" {
		t.Errorf("expected [TS], got %v", atom.Aliases)
	}
}
