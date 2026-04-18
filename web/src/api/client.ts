const API_BASE = '/api';
const API_KEY = import.meta.env.VITE_API_KEY || 'dev';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}?api_key=${API_KEY}`, {
    ...options,
    headers: {
      ...options?.headers,
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `请求失败: ${res.status}`);
  }
  return res.json();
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

export const api = {
  query: (q: string, mode: 'document' | 'relation') =>
    request<QueryResponse>('/query', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ query: q, mode }),
    }),

  upload: (file: File) => {
    const form = new FormData();
    form.append('file', file);
    return request<UploadResponse>('/upload', {
      method: 'POST',
      body: form,
    });
  },

  getTask: (id: string) => request<UploadTask>(`/tasks/${id}`),

  getPendingAtoms: () =>
    request<{ atoms: KnowledgeAtom[] }>('/atoms/pending'),

  validateAtom: (id: string) =>
    request<{ status: string }>(`/atoms/${id}/validate`, { method: 'PUT' }),
};
