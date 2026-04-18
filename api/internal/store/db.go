package store

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zhengjianqiao/lab-x/internal/model"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// Ping verifies the database connection.
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// CreateAtom inserts a new knowledge atom with embedding.
// On unique constraint violation (duplicate subject+predicate+object), it supersedes the old one.
func (s *Store) CreateAtom(ctx context.Context, atom *model.KnowledgeAtom, embedding []float32, changedBy string) (*model.KnowledgeAtom, error) {
	id := uuid.NewString()
	now := time.Now()

	var actualID string
	var version int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO knowledge_atoms (id, subject, subject_type, predicate, object, document_id, source_url, source_text, extracted_at, confidence, aliases, status, embedding)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'active', $12::vector)
		ON CONFLICT (subject, predicate, object) DO UPDATE SET
			version = knowledge_atoms.version + 1,
			document_id = EXCLUDED.document_id,
			source_url = EXCLUDED.source_url,
			source_text = EXCLUDED.source_text,
			extracted_at = EXCLUDED.extracted_at,
			confidence = EXCLUDED.confidence,
			aliases = EXCLUDED.aliases,
			embedding = EXCLUDED.embedding,
			status = 'active',
			validated = FALSE
		RETURNING id, version
	`, id, atom.Subject, atom.SubjectType, atom.Predicate, atom.Object,
		atom.DocumentID, atom.SourceURL, atom.SourceText, now, atom.Confidence, atom.Aliases, formatEmbedding(embedding)).Scan(&actualID, &version)

	if err != nil {
		return nil, fmt.Errorf("insert atom: %w", err)
	}

	// Record change
	changeType := "created"
	if version > 1 {
		changeType = "updated"
	}
	s.logChange(ctx, actualID, changeType, nil, atom, changedBy)

	atom.ID = actualID
	atom.Version = version
	atom.ExtractedAt = now
	atom.Status = "active"
	return atom, nil
}

// SupersedeAtom marks an atom as superseded and records the change.
func (s *Store) SupersedeAtom(ctx context.Context, atomID string, changedBy string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE knowledge_atoms SET status = 'superseded' WHERE id = $1
	`, atomID)
	if err != nil {
		return fmt.Errorf("supersede atom: %w", err)
	}
	s.logChange(ctx, atomID, "superseded", nil, nil, changedBy)
	return nil
}

// ValidateAtom marks an atom as validated.
func (s *Store) ValidateAtom(ctx context.Context, atomID string, changedBy string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE knowledge_atoms SET validated = TRUE WHERE id = $1
	`, atomID)
	if err != nil {
		return fmt.Errorf("validate atom: %w", err)
	}
	s.logChange(ctx, atomID, "validated", nil, nil, changedBy)
	return nil
}

// QueryByEmbedding performs vector similarity search for active atoms with permission filtering.
func (s *Store) QueryByEmbedding(ctx context.Context, embedding []float32, teamName string, limit int) ([]*model.KnowledgeAtom, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.version, a.subject, a.subject_type, a.predicate, a.object,
		       a.document_id, a.source_url, a.source_text, a.extracted_at, a.confidence, a.validated, a.aliases, a.status
		FROM knowledge_atoms a
		JOIN documents d ON d.id = a.document_id
		WHERE a.status = 'active'
		  AND d.status = 'published'
		  AND (d.access_level = 'public' OR d.owner_team = $1)
		ORDER BY a.embedding <=> $2::vector
		LIMIT $3
	`, teamName, formatEmbedding(embedding), limit)
	if err != nil {
		return nil, fmt.Errorf("query by embedding: %w", err)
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

// TraverseGraph performs 1-2 hop graph traversal from given atom IDs with permission filtering.
func (s *Store) TraverseGraph(ctx context.Context, atomIDs []string, teamName string, maxDepth int) ([]*model.KnowledgeAtom, error) {
	if len(atomIDs) == 0 {
		return nil, nil
	}
	if maxDepth > 2 {
		maxDepth = 2
	}

	query := `
		WITH RECURSIVE graph AS (
			SELECT to_atom_id AS atom_id, 1 AS depth
			FROM knowledge_relations
			WHERE from_atom_id = ANY($1)
			UNION ALL
			SELECT r.to_atom_id, g.depth + 1
			FROM knowledge_relations r
			JOIN graph g ON r.from_atom_id = g.atom_id
			WHERE g.depth < $2
		)
		SELECT DISTINCT a.id, a.version, a.subject, a.subject_type, a.predicate, a.object,
		       a.document_id, a.source_url, a.source_text, a.extracted_at, a.confidence, a.validated, a.aliases, a.status
		FROM graph g
		JOIN knowledge_atoms a ON a.id = g.atom_id
		JOIN documents d ON d.id = a.document_id
		WHERE a.status = 'active'
		  AND d.status = 'published'
		  AND (d.access_level = 'public' OR d.owner_team = $3)
	`

	rows, err := s.pool.Query(ctx, query, atomIDs, maxDepth, teamName)
	if err != nil {
		return nil, fmt.Errorf("traverse graph: %w", err)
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

// GetPendingAtoms returns atoms with confidence < 0.7 or unvalidated.
func (s *Store) GetPendingAtoms(ctx context.Context, limit int) ([]*model.KnowledgeAtom, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, version, subject, subject_type, predicate, object,
		       document_id, source_url, source_text, extracted_at, confidence, validated, aliases, status
		FROM knowledge_atoms
		WHERE status = 'active' AND (confidence < 0.7 OR validated = FALSE)
		ORDER BY extracted_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("get pending atoms: %w", err)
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

// CreateRelation inserts a graph relation between two atoms.
func (s *Store) CreateRelation(ctx context.Context, rel *model.KnowledgeRelation) error {
	id := uuid.NewString()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO knowledge_relations (id, from_atom_id, to_atom_id, relation_type, confidence, source_url)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, id, rel.FromAtomID, rel.ToAtomID, rel.RelationType, rel.Confidence, rel.SourceURL)
	if err != nil {
		return fmt.Errorf("insert relation: %w", err)
	}
	rel.ID = id
	return nil
}

// CreateUploadTask creates a new upload task.
func (s *Store) CreateUploadTask(ctx context.Context, filename string) (*model.UploadTask, error) {
	id := uuid.NewString()
	now := time.Now()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO upload_tasks (id, filename, status, created_at) VALUES ($1, $2, 'pending', $3)
	`, id, filename, now)
	if err != nil {
		return nil, fmt.Errorf("create upload task: %w", err)
	}
	return &model.UploadTask{ID: id, Filename: filename, Status: "pending", CreatedAt: now}, nil
}

// UpdateUploadTask updates the status of an upload task.
func (s *Store) UpdateUploadTask(ctx context.Context, id string, status string, atomsExtracted int, errMsg string) error {
	now := time.Now()
	var completedAt *time.Time
	if status == "completed" || status == "failed" {
		completedAt = &now
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE upload_tasks SET status = $1, atoms_extracted = $2, error_message = $3, completed_at = COALESCE($4, completed_at) WHERE id = $5
	`, status, atomsExtracted, sql.NullString{String: errMsg, Valid: errMsg != ""}, completedAt, id)
	return err
}

// GetUploadTask returns an upload task by ID.
func (s *Store) GetUploadTask(ctx context.Context, id string) (*model.UploadTask, error) {
	t := &model.UploadTask{}
	var errMsg sql.NullString
	err := s.pool.QueryRow(ctx, `
		SELECT id, filename, status, atoms_extracted, error_message, created_at, completed_at
		FROM upload_tasks WHERE id = $1
	`, id).Scan(&t.ID, &t.Filename, &t.Status, &t.AtomsExtracted, &errMsg, &t.CreatedAt, &t.CompletedAt)
	if err != nil {
		return nil, fmt.Errorf("get upload task: %w", err)
	}
	if errMsg.Valid {
		t.ErrorMessage = errMsg.String
		if t.Status == "completed" && errMsg.String != "" {
			t.Warnings = []string{errMsg.String}
		}
	}
	return t, nil
}

// GetUpdateCount returns the number of changes for an atom in the last N days.
func (s *Store) GetUpdateCount(ctx context.Context, atomID string, days int) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM atom_changes
		WHERE atom_id = $1 AND changed_at > NOW() - ($2 || ' days')::INTERVAL
	`, atomID, days).Scan(&count)
	return count, err
}

// ValidateAPIKey checks if an API key is valid.
func (s *Store) ValidateAPIKey(ctx context.Context, key string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM api_keys WHERE key_hash = $1)`, key).Scan(&exists)
	return exists, err
}

func (s *Store) logChange(ctx context.Context, atomID, changeType string, oldValue, newValue any, changedBy string) {
	id := uuid.NewString()
	_, err := s.pool.Exec(ctx, `
		INSERT INTO atom_changes (id, atom_id, change_type, old_value, new_value, changed_by)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, id, atomID, changeType, oldValue, newValue, changedBy)
	if err != nil {
		slog.Error("failed to log atom change", "error", err, "atom_id", atomID)
	}
}

func formatEmbedding(vec []float32) string {
	if len(vec) == 0 {
		return ""
	}
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = fmt.Sprintf("%f", v)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
