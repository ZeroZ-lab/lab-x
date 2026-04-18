-- Plan B: 双知识库文档底座
-- 文档成为一等实体，atom 关联 document，API Key 绑定团队

-- Step 1: Create documents table
CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    filename TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    version INT NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived', 'stale')),
    authority TEXT NOT NULL DEFAULT 'community' CHECK (authority IN ('official', 'community', 'imported')),
    owner_team TEXT NOT NULL DEFAULT 'default',
    access_level TEXT NOT NULL DEFAULT 'public' CHECK (access_level IN ('public', 'team', 'private')),
    content_hash TEXT NOT NULL,
    embedding VECTOR(1024),
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (content_hash)
);

-- Step 2: Add nullable document_id to knowledge_atoms
ALTER TABLE knowledge_atoms ADD COLUMN document_id UUID REFERENCES documents(id) ON DELETE CASCADE;

-- Step 3: Backfill — 为现有 atom 创建对应的 document
-- 每个 unique source_url 生成一个 document
-- Note: backfill 用 md5(source_url) 作为 content_hash，与 SHA-256 不会碰撞
INSERT INTO documents (id, title, filename, content, content_hash, authority, owner_team, access_level, status)
SELECT
  gen_random_uuid(),
  split_part(source_url, '://', 2),
  split_part(source_url, '://', 2),
  '',  -- 原始 content 未保存，留空
  md5(source_url),
  'community',
  'default',
  'public',
  'published'
FROM (SELECT DISTINCT source_url FROM knowledge_atoms) sub;

-- Step 4: 关联 atom 到 document (通过 source_url 匹配)
UPDATE knowledge_atoms a
SET document_id = d.id
FROM documents d
WHERE d.filename = split_part(a.source_url, '://', 2);

-- Step 5: 暂时不加 NOT NULL 约束，代码层面保证新 atom 必须有 document_id
-- ALTER TABLE knowledge_atoms ALTER COLUMN document_id SET NOT NULL;

-- Step 6: Update api_keys — 绑定团队
ALTER TABLE api_keys ADD COLUMN team_name TEXT NOT NULL DEFAULT 'default';

-- Step 7: Indexes
CREATE INDEX idx_atoms_document_id ON knowledge_atoms(document_id);
CREATE INDEX idx_documents_owner_team ON documents(owner_team);
CREATE INDEX idx_documents_access_level ON documents(access_level);
CREATE INDEX idx_documents_embedding ON documents USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
-- Note: IVFFlat 需要约 1000+ 行才有效. 数据量小时用顺序扫描，不影响正确性.
-- 数据增长后跑: REINDEX INDEX idx_documents_embedding;
CREATE INDEX idx_documents_status ON documents(status) WHERE status = 'published';
