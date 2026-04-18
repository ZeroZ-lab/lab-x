package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/zhengjianqiao/lab-x/internal/model"
)

// CreateDocument inserts a new document. If content_hash already exists,
// it bumps the version and archives the old one.
func (s *Store) CreateDocument(ctx context.Context, doc *model.Document, embedding []float32) (*model.Document, error) {
	id := uuid.NewString()
	now := time.Now()

	// Archive old version if same content_hash exists
	var oldDoc model.Document
	err := s.pool.QueryRow(ctx, `
		SELECT id, version FROM documents WHERE content_hash = $1 AND status != 'archived'
	`, doc.ContentHash).Scan(&oldDoc.ID, &oldDoc.Version)
	if err == nil {
		// Archive old version
		_, _ = s.pool.Exec(ctx, `UPDATE documents SET status = 'archived' WHERE id = $1`, oldDoc.ID)
		doc.Version = oldDoc.Version + 1
	}

	var actualID string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO documents (id, title, filename, content, version, status, authority, owner_team, access_level, content_hash, embedding, uploaded_at)
		VALUES ($1, $2, $3, $4, $5, 'draft', $6, $7, $8, $9, $10::vector, $11)
		RETURNING id
	`, id, doc.Title, doc.Filename, doc.Content, doc.Version,
		doc.Authority, doc.OwnerTeam, doc.AccessLevel, doc.ContentHash,
		formatEmbedding(embedding), now).Scan(&actualID)
	if err != nil {
		return nil, fmt.Errorf("insert document: %w", err)
	}

	doc.ID = actualID
	doc.UploadedAt = now
	return doc, nil
}

// PublishDocument sets document status to published.
func (s *Store) PublishDocument(ctx context.Context, docID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE documents SET status = 'published' WHERE id = $1`, docID)
	if err != nil {
		return fmt.Errorf("publish document: %w", err)
	}
	return nil
}

// GetDocument returns a document by ID.
func (s *Store) GetDocument(ctx context.Context, id string) (*model.Document, error) {
	d := &model.Document{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, filename, content, version, status, authority, owner_team, access_level, uploaded_at
		FROM documents WHERE id = $1
	`, id).Scan(&d.ID, &d.Title, &d.Filename, &d.Content, &d.Version, &d.Status,
		&d.Authority, &d.OwnerTeam, &d.AccessLevel, &d.UploadedAt)
	if err != nil {
		return nil, fmt.Errorf("get document: %w", err)
	}
	return d, nil
}

// ListDocuments returns documents visible to the given team.
func (s *Store) ListDocuments(ctx context.Context, teamName string, limit int) ([]*model.Document, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.title, d.filename, d.version, d.status, d.authority, d.owner_team, d.access_level, d.uploaded_at,
		       COUNT(a.id)::int AS atom_count
		FROM documents d
		LEFT JOIN knowledge_atoms a ON a.document_id = d.id AND a.status = 'active'
		WHERE d.status != 'archived'
		  AND (d.access_level = 'public' OR d.owner_team = $1)
		GROUP BY d.id
		ORDER BY d.uploaded_at DESC
		LIMIT $2
	`, teamName, limit)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		d := &model.Document{}
		if err := rows.Scan(&d.ID, &d.Title, &d.Filename, &d.Version, &d.Status, &d.Authority,
			&d.OwnerTeam, &d.AccessLevel, &d.UploadedAt, &d.AtomCount); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

// GetDocumentAtoms returns atoms belonging to a document.
func (s *Store) GetDocumentAtoms(ctx context.Context, docID string, limit int) ([]*model.KnowledgeAtom, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, version, subject, subject_type, predicate, object, document_id,
		       source_url, source_text, extracted_at, confidence, validated, aliases, status
		FROM knowledge_atoms
		WHERE document_id = $1 AND status = 'active'
		ORDER BY confidence DESC
		LIMIT $2
	`, docID, limit)
	if err != nil {
		return nil, fmt.Errorf("get document atoms: %w", err)
	}
	defer rows.Close()

	var atoms []*model.KnowledgeAtom
	for rows.Next() {
		a := &model.KnowledgeAtom{}
		if err := rows.Scan(&a.ID, &a.Version, &a.Subject, &a.SubjectType, &a.Predicate, &a.Object,
			&a.DocumentID, &a.SourceURL, &a.SourceText, &a.ExtractedAt, &a.Confidence, &a.Validated, &a.Aliases, &a.Status); err != nil {
			return nil, fmt.Errorf("scan atom: %w", err)
		}
		atoms = append(atoms, a)
	}
	return atoms, rows.Err()
}

// QueryDocuments performs vector search on documents table with permission filtering.
func (s *Store) QueryDocuments(ctx context.Context, embedding []float32, teamName string, limit int) ([]*model.Document, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.title, d.filename, d.version, d.status, d.authority, d.owner_team, d.access_level, d.uploaded_at
		FROM documents d
		WHERE d.status = 'published'
		  AND (d.access_level = 'public' OR d.owner_team = $1)
		ORDER BY d.embedding <=> $2::vector
		LIMIT $3
	`, teamName, formatEmbedding(embedding), limit)
	if err != nil {
		return nil, fmt.Errorf("query documents: %w", err)
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		d := &model.Document{}
		if err := rows.Scan(&d.ID, &d.Title, &d.Filename, &d.Version, &d.Status, &d.Authority,
			&d.OwnerTeam, &d.AccessLevel, &d.UploadedAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

// IsStale checks if a document is older than the stale threshold.
func IsStale(doc *model.Document, threshold time.Duration) bool {
	if doc.Status != "published" {
		return false
	}
	return time.Since(doc.UploadedAt) > threshold
}

// GetAPIKeyTeam returns the team name associated with an API key hash.
func (s *Store) GetAPIKeyTeam(ctx context.Context, keyHash string) (string, error) {
	var team string
	err := s.pool.QueryRow(ctx, `SELECT team_name FROM api_keys WHERE key_hash = $1`, keyHash).Scan(&team)
	if err != nil {
		return "", fmt.Errorf("get api key team: %w", err)
	}
	return team, nil
}
