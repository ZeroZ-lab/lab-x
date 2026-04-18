package model

import "time"

// Document is a first-class entity representing an uploaded document.
type Document struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Filename    string    `json:"filename"`
	Content     string    `json:"content,omitempty"`
	Version     int       `json:"version"`
	Status      string    `json:"status"`      // draft, published, archived, stale
	Authority   string    `json:"authority"`    // official, community, imported
	OwnerTeam   string    `json:"owner_team"`
	AccessLevel string    `json:"access_level"` // public, team, private
	ContentHash string    `json:"-"`
	UploadedAt  time.Time `json:"uploaded_at"`
	AtomCount   int       `json:"atom_count,omitempty"`
}

// KnowledgeAtom is the core knowledge unit extracted from documents.
type KnowledgeAtom struct {
	ID          string    `json:"id"`
	Version     int       `json:"version"`
	Subject     string    `json:"subject" binding:"required"`
	SubjectType string    `json:"subject_type" binding:"required,oneof=service team api concept person"`
	Predicate   string    `json:"predicate" binding:"required"`
	Object      string    `json:"object" binding:"required"`
	DocumentID  string    `json:"document_id"`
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
	Warnings       []string   `json:"warnings,omitempty"`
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
	Mode  string `json:"mode"` // "document" or "relation", default "relation"
}

// QueryResponse is the output of the query API with knowledge card.
type QueryResponse struct {
	Answer      string         `json:"answer"`
	Card        *KnowledgeCard `json:"card,omitempty"`
	Documents   []Document     `json:"documents,omitempty"` // document mode results
	Sources     []SourceRef    `json:"sources"`
	Mode        string         `json:"mode,omitempty"`
	Degraded    bool           `json:"degraded,omitempty"`
	Warnings    []string       `json:"warnings,omitempty"`
	QueryTimeMs int64          `json:"query_time_ms"`
}

// DocumentRef is document metadata attached to a source reference.
type DocumentRef struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Version      int    `json:"version"`
	Authority    string `json:"authority"`
	Status       string `json:"status"`
	StaleWarning bool   `json:"stale_warning"`
}

// SourceRef is a reference to the source document.
type SourceRef struct {
	URL          string       `json:"url"`
	Text         string       `json:"text"`
	Relevance    float64      `json:"relevance"`
	Document     *DocumentRef `json:"document,omitempty"`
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
