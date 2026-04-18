-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Core knowledge atoms table
CREATE TABLE knowledge_atoms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version INT NOT NULL DEFAULT 1,
    subject TEXT NOT NULL,
    subject_type TEXT NOT NULL CHECK (subject_type IN ('service', 'team', 'api', 'concept', 'person')),
    predicate TEXT NOT NULL,
    object TEXT NOT NULL,
    source_url TEXT NOT NULL,
    source_text TEXT NOT NULL,
    extracted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    confidence FLOAT NOT NULL CHECK (confidence >= 0 AND confidence <= 1),
    validated BOOLEAN NOT NULL DEFAULT FALSE,
    aliases TEXT[] NOT NULL DEFAULT '{}',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'superseded', 'stale')),
    embedding VECTOR(1024),

    -- Dedup: prevent duplicate atoms for same triple
    UNIQUE (subject, predicate, object)
);

-- Graph relations (adjacency list)
CREATE TABLE knowledge_relations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_atom_id UUID NOT NULL REFERENCES knowledge_atoms(id) ON DELETE CASCADE,
    to_atom_id UUID NOT NULL REFERENCES knowledge_atoms(id) ON DELETE CASCADE,
    relation_type TEXT NOT NULL,
    confidence FLOAT,
    source_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Change history (CEO scope: knowledge change tracking)
CREATE TABLE atom_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    atom_id UUID NOT NULL REFERENCES knowledge_atoms(id) ON DELETE CASCADE,
    change_type TEXT NOT NULL CHECK (change_type IN ('created', 'updated', 'superseded', 'validated', 'stale')),
    old_value JSONB,
    new_value JSONB,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    changed_by TEXT NOT NULL DEFAULT 'system'
);

-- Upload task tracking
CREATE TABLE upload_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'parsing', 'extracting', 'completed', 'failed')),
    atoms_extracted INT NOT NULL DEFAULT 0,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

-- API keys for basic auth
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key_hash TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_atoms_subject ON knowledge_atoms(subject);
CREATE INDEX idx_atoms_subject_type ON knowledge_atoms(subject_type);
CREATE INDEX idx_atoms_status_active ON knowledge_atoms(status) WHERE status = 'active';
CREATE INDEX idx_atoms_embedding ON knowledge_atoms USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_relations_from ON knowledge_relations(from_atom_id);
CREATE INDEX idx_relations_to ON knowledge_relations(to_atom_id);
CREATE INDEX idx_changes_atom_time ON atom_changes(atom_id, changed_at DESC);
CREATE INDEX idx_upload_tasks_status ON upload_tasks(status);
