import { useState, useEffect } from 'react';
import { Search, Loader2, FileSearch } from 'lucide-react';
import { Link } from 'react-router-dom';
import { api, type QueryResponse } from '../api/client';
import { useSpace } from '../context/SpaceContext';

export default function QueryPage() {
  const { currentKey } = useSpace();
  const [mode, setMode] = useState<'document' | 'relation'>('relation');
  const [query, setQuery] = useState('');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<QueryResponse | null>(null);
  const [error, setError] = useState('');

  // Clear results on space switch
  useEffect(() => {
    setResult(null);
    setError('');
  }, [currentKey]);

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

  const handleModeSwitch = (newMode: 'document' | 'relation') => {
    setMode(newMode);
    setResult(null);
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleQuery();
    }
  };

  const authorityBadge = (auth: string) => {
    if (auth === 'official') return 'badge badge-success';
    if (auth === 'imported') return 'badge badge-warning';
    return 'badge badge-danger';
  };

  const statusBadge = (status: string) => {
    if (status === 'draft') return <span className="badge badge-warning">草稿</span>;
    if (status === 'stale') return <span className="badge badge-danger">可能过期</span>;
    if (status === 'archived') return <span style={{ textDecoration: 'line-through', color: 'var(--text-muted)' }}>已归档</span>;
    return null;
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
            onClick={() => handleModeSwitch('relation')}
            disabled={loading}
          >
            关系模式
            <span>查依赖与知识关系</span>
          </button>
          <button
            className={`mode-chip${mode === 'document' ? ' active' : ''}`}
            onClick={() => handleModeSwitch('document')}
            disabled={loading}
          >
            文档模式
            <span>找原文与权威版本</span>
          </button>
        </div>

        <div className="query-input-row">
          <textarea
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
            rows={1}
            style={{ resize: 'none', minHeight: 40, maxHeight: 120 }}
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

      {!result && !loading && !error && (
        <div className="empty-state">
          <FileSearch size={48} style={{ color: 'var(--text-muted)', marginBottom: 16 }} />
          <h3 style={{ color: 'var(--text-secondary)', marginBottom: 8 }}>
            输入问题开始查询
          </h3>
          <p style={{ color: 'var(--text-muted)', fontSize: 14, marginBottom: 16 }}>
            {mode === 'relation'
              ? '例如：PaymentService 依赖哪些服务？'
              : '例如：支付服务的最新设计文档在哪里？'}
          </p>
          <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            还没有文档？<Link to="/upload" style={{ color: 'var(--accent)' }}>上传文档</Link>后即可查询
          </p>
        </div>
      )}

      {result && (
        <>
          <div className="answer-block">{result.answer}</div>

          {result.degraded && result.warnings && result.warnings.length > 0 && (
            <div className="card" style={{ borderColor: 'var(--warning)', background: 'var(--warning-bg)', marginBottom: 16, marginTop: 12 }}>
              <p style={{ color: 'var(--warning)', marginBottom: 8, fontSize: 13 }}>
                结果包含降级证据，建议核对来源
              </p>
              {result.warnings.map((warning, i) => (
                <p key={i} style={{ color: 'var(--text-secondary)', fontSize: 12, marginBottom: 2 }}>
                  {warning}
                </p>
              ))}
            </div>
          )}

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
                      <span className={authorityBadge(doc.authority)}>{doc.authority}</span>
                    </div>
                    <div className="document-result-meta">
                      <span>{doc.filename}</span>
                      <span>v{doc.version}</span>
                      <span>{doc.access_level}</span>
                      {statusBadge(doc.status)}
                    </div>
                    <p className="document-result-owner">
                      所属团队：{doc.owner_team}
                    </p>
                  </div>
                ))}
              </div>
            </div>
          )}

          {result.mode === 'document' && result.documents && result.documents.length === 0 && (
            <div className="empty-state" style={{ marginTop: 16, padding: '24px 0' }}>
              <p style={{ color: 'var(--text-muted)', fontSize: 14 }}>
                没有找到匹配文档。
                <button
                  onClick={() => handleModeSwitch('relation')}
                  style={{ background: 'none', border: 'none', color: 'var(--accent)', cursor: 'pointer', padding: 0, font: 'inherit' }}
                >
                  切换到关系模式
                </button>
              </p>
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
                      {result.card.endpoints.map((ep, i) => (
                        <span key={i} className="tag">{ep}</span>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </div>
          )}

          {result.mode !== 'document' && result.sources.length === 0 && (
            <div className="empty-state" style={{ marginTop: 16, padding: '24px 0' }}>
              <p style={{ color: 'var(--text-muted)', fontSize: 14 }}>
                没有找到相关知识。
                <button
                  onClick={() => handleModeSwitch('document')}
                  style={{ background: 'none', border: 'none', color: 'var(--accent)', cursor: 'pointer', padding: 0, font: 'inherit' }}
                >
                  试试文档模式
                </button>
              </p>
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
                        {s.document.title} · v{s.document.version} · <span className={authorityBadge(s.document.authority)} style={{ fontSize: 10 }}>{s.document.authority}</span>
                        {s.document.stale_warning && <span style={{ color: 'var(--warning)', marginLeft: 6 }}>可能过期</span>}
                      </span>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}

          <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 12 }}>
            查询耗时 {result.query_time_ms}ms · {result.mode === 'document' ? '文档模式' : '关系模式'}
          </p>
        </>
      )}
    </>
  );
}
