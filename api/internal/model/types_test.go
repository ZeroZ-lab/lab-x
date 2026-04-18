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
		Documents:   []Document{{ID: "doc-1", Title: "Spec", Authority: "official", Version: 2}},
		Sources:     []SourceRef{{URL: "test.md", Text: "some text", Relevance: 0.9}},
		Mode:        "relation",
		Degraded:    true,
		Warnings:    []string{"graph fallback"},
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
	if len(resp.Documents) != 1 {
		t.Errorf("expected 1 document result, got %d", len(resp.Documents))
	}
	if resp.Mode != "relation" {
		t.Errorf("expected relation mode, got %s", resp.Mode)
	}
	if !resp.Degraded {
		t.Error("expected degraded=true")
	}
	if len(resp.Warnings) != 1 {
		t.Errorf("expected 1 warning, got %d", len(resp.Warnings))
	}
	if resp.QueryTimeMs != 150 {
		t.Errorf("expected 150ms, got %d", resp.QueryTimeMs)
	}
}

func TestQueryResponse_DocumentModeContract(t *testing.T) {
	resp := QueryResponse{
		Mode: "document",
		Documents: []Document{
			{ID: "doc-1", Title: "Payment Design", Authority: "official", Version: 3},
		},
		Warnings: []string{"contains stale documents"},
	}

	if resp.Mode != "document" {
		t.Fatalf("expected document mode, got %s", resp.Mode)
	}
	if len(resp.Documents) != 1 {
		t.Fatalf("expected one document result, got %d", len(resp.Documents))
	}
	if resp.Documents[0].Authority != "official" {
		t.Fatalf("expected official document authority, got %s", resp.Documents[0].Authority)
	}
	if len(resp.Warnings) != 1 {
		t.Fatalf("expected one warning, got %d", len(resp.Warnings))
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
		Warnings:       []string{"partial success"},
	}
	if task.Status != "completed" {
		t.Errorf("expected completed, got %s", task.Status)
	}
	if task.AtomsExtracted != 5 {
		t.Errorf("expected 5, got %d", task.AtomsExtracted)
	}
	if len(task.Warnings) != 1 {
		t.Errorf("expected 1 warning, got %d", len(task.Warnings))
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
