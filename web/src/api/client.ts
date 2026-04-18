const API_BASE = '/api';

// --- Auth helpers ---
// Space-scoped key: read from localStorage (set by SpaceContext)
function spaceKey(): string {
  return localStorage.getItem('labx_current_key') || '';
}

// Admin key: read from env var (set at build time)
const ADMIN_KEY = import.meta.env.VITE_ADMIN_API_KEY || '';

function authHeaders(key: string): Record<string, string> {
  return key ? { 'X-API-Key': key } : {};
}

// --- Space-scoped API (uses current space key) ---
async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const key = spaceKey();
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      ...authHeaders(key),
      ...(options?.headers || {}),
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `请求失败: ${res.status}`);
  }
  return res.json();
}

// --- Admin API (uses admin key for space CRUD) ---
async function adminRequest<T>(path: string, options?: RequestInit): Promise<T> {
  if (!ADMIN_KEY) throw new Error('未配置管理员密钥');
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      ...authHeaders(ADMIN_KEY),
      ...(options?.headers || {}),
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `请求失败: ${res.status}`);
  }
  return res.json();
}

// --- Types ---
export interface Space {
  id: string;
  name: string;
  slug: string;
  description: string;
  icon?: string;
  created_at: string;
  updated_at: string;
}

export interface APIKeyEntry {
  id: string;
  name: string;
  key_prefix: string;
  created_at: string;
  last_used_at?: string;
}

export interface SpaceInfo {
  space: Space;
  key_prefix: string;
}

export interface KeyEntry {
  key: string;
  spaceName: string;
  spaceSlug: string;
  addedAt: string;
}

export interface KnowledgeCard {
  name: string;
  type: string;
  owner: string;
  last_updated: string;
  dependencies: string[];
  endpoints: string[];
  source_url: string;
  confidence: number;
  updates_last_7d: number;
}

export interface SourceRef {
  url: string;
  text: string;
  relevance: number;
  document?: {
    id: string;
    title: string;
    version: number;
    authority: string;
    status: string;
    stale_warning: boolean;
  };
}

export interface DocumentResult {
  id: string;
  title: string;
  filename: string;
  version: number;
  status: string;
  authority: string;
  owner_team: string;
  access_level: string;
  uploaded_at: string;
  atom_count?: number;
}

export interface QueryResponse {
  answer: string;
  card: KnowledgeCard | null;
  documents?: DocumentResult[];
  sources: SourceRef[];
  mode?: string;
  degraded?: boolean;
  warnings?: string[];
  query_time_ms: number;
}

export interface UploadResponse {
  task_id: string;
  status: string;
  message: string;
}

export interface UploadTask {
  id: string;
  filename: string;
  status: string;
  atoms_extracted: number;
  error_message: string;
  warnings?: string[];
  created_at: string;
  completed_at: string | null;
}

export interface KnowledgeAtom {
  id: string;
  version: number;
  subject: string;
  subject_type: string;
  predicate: string;
  object: string;
  source_url: string;
  source_text: string;
  extracted_at: string;
  confidence: number;
  validated: boolean;
  aliases: string[];
  status: string;
}

// --- Space-scoped API methods ---
export const api = {
  // Get current space info (from space-scoped key)
  getSpaceInfo: () => request<SpaceInfo>('/space'),

  // Query
  query: (q: string, mode: 'document' | 'relation') =>
    request<QueryResponse>('/query', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ query: q, mode }),
    }),

  // Upload
  upload: (file: File) => {
    const form = new FormData();
    form.append('file', file);
    return request<UploadResponse>('/upload', {
      method: 'POST',
      body: form,
    });
  },

  // Task
  getTask: (id: string) => request<UploadTask>(`/tasks/${id}`),

  // Atoms
  getPendingAtoms: () =>
    request<{ atoms: KnowledgeAtom[] }>('/atoms/pending'),

  validateAtom: (id: string) =>
    request<{ status: string }>(`/atoms/${id}/validate`, { method: 'PUT' }),
};

// --- Admin API methods (for space CRUD) ---
export const adminApi = {
  createSpace: (name: string, slug?: string, description?: string) =>
    adminRequest<Space>('/spaces', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, slug, description }),
    }),

  listSpaces: () => adminRequest<Space[]>('/spaces'),

  getSpace: (id: string) => adminRequest<Space>(`/spaces/${id}`),

  updateSpace: (id: string, data: { name?: string; description?: string; icon?: string }) =>
    adminRequest<Space>(`/spaces/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    }),

  deleteSpace: (id: string) =>
    adminRequest<void>(`/spaces/${id}`, { method: 'DELETE' }),

  createKey: (spaceId: string, name: string) =>
    adminRequest<{ key: string; key_prefix: string }>(`/spaces/${spaceId}/keys`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    }),

  listKeys: (spaceId: string) =>
    adminRequest<APIKeyEntry[]>(`/spaces/${spaceId}/keys`),

  deleteKey: (spaceId: string, keyId: string) =>
    adminRequest<void>(`/spaces/${spaceId}/keys/${keyId}`, { method: 'DELETE' }),
};

// --- localStorage helpers for key management ---
export function getStoredKeys(): KeyEntry[] {
  try {
    return JSON.parse(localStorage.getItem('labx_keys') || '[]');
  } catch {
    return [];
  }
}

export function addStoredKey(entry: KeyEntry): void {
  const keys = getStoredKeys();
  // Avoid duplicate keys
  if (!keys.some(k => k.key === entry.key)) {
    keys.push(entry);
    localStorage.setItem('labx_keys', JSON.stringify(keys));
  }
}

export function removeStoredKey(key: string): void {
  const keys = getStoredKeys().filter(k => k.key !== key);
  localStorage.setItem('labx_keys', JSON.stringify(keys));
}

export function setCurrentKey(key: string): void {
  localStorage.setItem('labx_current_key', key);
}

export function getCurrentKey(): string {
  return localStorage.getItem('labx_current_key') || '';
}

export function hasAdminKey(): boolean {
  return !!ADMIN_KEY;
}