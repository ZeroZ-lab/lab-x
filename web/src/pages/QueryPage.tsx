import { useState } from 'react';
import { Search, Loader2 } from 'lucide-react';
import { api, type QueryResponse } from '../api/client';

export default function QueryPage() {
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
      const res = await api.query(query);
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
        <p>用自然语言查询企业知识库，获取结构化的知识卡片</p>
      </div>

      <div className="query-container">
        <div className="query-input-row">
          <input
            className="input-field"
            placeholder="输入问题，例如：PaymentService 依赖哪些服务？"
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
          <div className="answer-block">{result.answer}</div>

          {result.card && (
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

          {result.sources.length > 0 && (
            <div className="sources-list" style={{ marginTop: 16 }}>
              <h4 style={{ fontSize: 13, color: 'var(--text-muted)', marginBottom: 8 }}>
                知识来源
              </h4>
              {result.sources.map((s, i) => (
                <div key={i} className="source-item">
                  <span className="source-relevance">
                    {Math.round(s.relevance * 100)}%
                  </span>
                  <span className="source-text">{s.text}</span>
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
