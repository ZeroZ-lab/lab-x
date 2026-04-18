import { useState } from 'react';
import { Search, Loader2 } from 'lucide-react';
import { api, type QueryResponse } from '../api/client';

export default function QueryPage() {
  const [mode, setMode] = useState<'document' | 'relation'>('relation');
  const [query, setQuery] = useState('');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<QueryResponse | null>(null);
  const [error, setError] = useState('');

  const handleQuery = async () => {
    if (!query.trim()) return;
    setLoading(true);
    setError('');
    setResult(null);
    try {
      const res = await api.query(query, mode);
      setResult(res);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleQuery();
    }
  };

  return (
    <>
      <div className="page-header">
        <h2>知识查询</h2>
        <p>
          {mode === 'relation'
            ? '关系模式适合查依赖、关联和综合答案'
            : '文档模式适合找原文、版本、权威来源和最新证据'}
        </p>
      </div>

      <div className="query-container">
        <div className="mode-switch" style={{ marginBottom: 14 }}>
          <button
            className={`mode-chip${mode === 'relation' ? ' active' : ''}`}
            onClick={() => setMode('relation')}
            disabled={loading}
          >
            关系模式
            <span>查依赖与知识关系</span>
          </button>
          <button
            className={`mode-chip${mode === 'document' ? ' active' : ''}`}
            onClick={() => setMode('document')}
            disabled={loading}
          >
            文档模式
            <span>找原文与权威版本</span>
          </button>
        </div>

        <div className="query-input-row">
          <input
            className="input-field"
            placeholder={
              mode === 'relation'
                ? '输入问题，例如：PaymentService 依赖哪些服务？'
                : '输入问题，例如：支付服务的最新设计文档在哪里？'
            }
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            disabled={loading}
          />
          <button
            className="btn btn-primary"
            onClick={handleQuery}
            disabled={loading || !query.trim()}
          >
            {loading ? <Loader2 size={16} className="loading-spinner" /> : <Search size={16} />}
            查询
          </button>
        </div>
      </div>

      {error && (
        <div className="card" style={{ borderColor: 'var(--danger)' }}>
          <p style={{ color: 'var(--danger)' }}>{error}</p>
        </div>
      )}

      {result && (
        <>
          {result.degraded && result.warnings && result.warnings.length > 0 && (
            <div className="card" style={{ borderColor: '#d1a954', marginBottom: 16 }}>
              <p style={{ color: '#d1a954', marginBottom: 8 }}>
                本次查询发生了降级或证据不完整的情况
              </p>
              {result.warnings.map((warning, i) => (
                <p key={i} style={{ color: 'var(--text-secondary)', fontSize: 13, marginBottom: 4 }}>
                  {warning}
                </p>
              ))}
            </div>
          )}

          <div className="answer-block">{result.answer}</div>

          {result.mode === 'document' && result.documents && result.documents.length > 0 && (
            <div style={{ marginTop: 16 }}>
              <h4 style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 8 }}>
                匹配文档
              </h4>
              <div className="document-results">
                {result.documents.map((doc) => (
                  <div key={doc.id} className="document-result-card">
                    <div className="document-result-header">
                      <h3>{doc.title}</h3>
                      <span className="badge badge-success">{doc.authority}</span>
                    </div>
                    <div className="document-result-meta">
                      <span>{doc.filename}</span>
                      <span>v{doc.version}</span>
                      <span>{doc.access_level}</span>
                      <span>{doc.status}</span>
                    </div>
                    <p className="document-result-owner">
                      所属团队：{doc.owner_team}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {result.mode !== 'document' && result.card && (
            <div className="knowledge-card">
              <div className="knowledge-card-header">
                <h3>{result.card.name}</h3>
                <span className="badge badge-success">
                  {Math.round(result.card.confidence * 100)}% 置信度
                </span>
              </div>
              <div className="knowledge-card-body">
                <div className="knowledge-card-meta">
                  <div className="meta-item">
                    <span className="label">类型</span>
                    <span className="value">{result.card.type}</span>
                  </div>
                  <div className="meta-item">
                    <span className="label">负责人</span>
                    <span className="value">{result.card.owner || '-'}</span>
                  </div>
                  <div className="meta-item">
                    <span className="label">最后更新</span>
                    <span className="value">{result.card.last_updated}</span>
                  </div>
                  <div className="meta-item">
                    <span className="label">近7天更新</span>
                    <span className="value">{result.card.updates_last_7d} 次</span>
                  </div>
                </div>

                {result.card.dependencies.length > 0 && (
                  <div style={{ marginBottom: 12 }}>
                    <span className="label" style={{ fontSize: 12, color: 'var(--text-muted)', display: 'block', marginBottom: 6 }}>
                      依赖
                    </span>
                    <div className="tag-list">
                      {result.card.dependencies.map((d, i) => (
                        <span key={i} className="tag tag-accent">{d}</span>
                      ))}
                    </div>
                  </div>
                )}

                {result.card.endpoints.length > 0 && (
                  <div>
                    <span className="label" style={{ fontSize: 12, color: 'var(--text-muted)', display: 'block', marginBottom: 6 }}>
                      接口
                    </span>
                    <div className="tag-list">
                      {result.card.endpoints.map((e, i) => (
                        <span key={i} className="tag">{e}</span>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </div>
          )}

          {result.mode !== 'document' && result.sources.length > 0 && (
            <div className="sources-list" style={{ marginTop: 16 }}>
              <h4 style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 8 }}>
                知识来源
              </h4>
              {result.sources.map((s, i) => (
                <div key={i} className="source-item">
                  <span className="source-relevance">
                    {Math.round(s.relevance * 100)}%
                  </span>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <span className="source-text">{s.text}</span>
                    {s.document && (
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                        {s.document.title} · v{s.document.version} · {s.document.authority}
                        {s.document.stale_warning ? ' · 可能过期' : ''}
                      </span>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}

          <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 12 }}>
            查询耗时 {result.query_time_ms}ms
          </p>
        </>
      )}
    </>
  );
}
