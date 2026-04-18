package model

import "time"

// KnowledgeAtom is the core knowledge unit extracted from documents.
type KnowledgeAtom struct {
	ID          string    `json:"id"`
	Version     int       `json:"version"`
	Subject     string    `json:"subject" binding:"required"`
	SubjectType string    `json:"subject_type" binding:"required,oneof=service team api concept person"`
	Predicate   string    `json:"predicate" binding:"required"`
	Object      string    `json:"object" binding:"required"`
	SourceURL   string    `json:"source_url"`
	SourceText  string    `json:"source_text"`
	ExtractedAt time.Time `json:"extracted_at"`
	Confidence  float64   `json:"confidence"`
	Validated   bool      `json:"validated"`
	Aliases     []string  `json:"aliases"`
	Status      string    `json:"status"`
}

// KnowledgeRelation represents a graph edge between two atoms.
type KnowledgeRelation struct {
	ID           string    `json:"id"`
	FromAtomID   string    `json:"from_atom_id"`
	ToAtomID     string    `json:"to_atom_id"`
	RelationType string    `json:"relation_type"`
	Confidence   float64   `json:"confidence"`
	SourceURL    string    `json:"source_url"`
	CreatedAt    time.Time `json:"created_at"`
}

// AtomChange tracks change history for a knowledge atom.
type AtomChange struct {
	ID         string    `json:"id"`
	AtomID     string    `json:"atom_id"`
	ChangeType string    `json:"change_type"`
	OldValue   any       `json:"old_value"`
	NewValue   any       `json:"new_value"`
	ChangedAt  time.Time `json:"changed_at"`
	ChangedBy  string    `json:"changed_by"`
}

// UploadTask tracks async document processing status.
type UploadTask struct {
	ID             string     `json:"id"`
	Filename       string     `json:"filename"`
	Status         string     `json:"status"`
	AtomsExtracted int        `json:"atoms_extracted"`
	ErrorMessage   string     `json:"error_message,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

// KnowledgeCard is the structured query response (CEO scope).
type KnowledgeCard struct {
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Owner         string   `json:"owner,omitempty"`
	LastUpdated   string   `json:"last_updated"`
	Dependencies  []string `json:"dependencies"`
	Endpoints     []string `json:"endpoints"`
	SourceURL     string   `json:"source_url"`
	Confidence    float64  `json:"confidence"`
	UpdatesLast7d int      `json:"updates_last_7d"`
}

// QueryRequest is the input for the query API.
type QueryRequest struct {
	Query string `json:"query" binding:"required,min=1,max=1000"`
}

// QueryResponse is the output of the query API with knowledge card.
type QueryResponse struct {
	Answer       string        `json:"answer"`
	Card         *KnowledgeCard `json:"card,omitempty"`
	Sources      []SourceRef   `json:"sources"`
	QueryTimeMs  int64         `json:"query_time_ms"`
}

// SourceRef is a reference to the source document.
type SourceRef struct {
	URL       string  `json:"url"`
	Text      string  `json:"text"`
	Relevance float64 `json:"relevance"`
}

// ExtractedAtom is the raw output from LLM extraction.
type ExtractedAtom struct {
	Subject     string   `json:"subject"`
	SubjectType string   `json:"subject_type"`
	Predicate   string   `json:"predicate"`
	Object      string   `json:"object"`
	Confidence  float64  `json:"confidence"`
	Aliases     []string `json:"aliases"`
	SourceText  string   `json:"source_text"`
}
