import { useState, useEffect } from 'react';
import { Database, CheckCircle, RefreshCw } from 'lucide-react';
import { api, type KnowledgeAtom } from '../api/client';
import { useSpace } from '../context/SpaceContext';

export default function AtomsPage() {
  const { currentKey } = useSpace();
  const [atoms, setAtoms] = useState<KnowledgeAtom[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const fetchAtoms = async () => {
    setLoading(true);
    setError('');
    try {
      const res = await api.getPendingAtoms();
      setAtoms(res.atoms || []);
    } catch (e: any) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchAtoms();
  }, [currentKey]);

  const handleValidate = async (id: string) => {
    try {
      await api.validateAtom(id);
      setAtoms((prev) =>
        prev.map((a) => (a.id === id ? { ...a, validated: true } : a))
      );
    } catch (e: any) {
      alert(e.message);
    }
  };

  const confidenceColor = (c: number) => {
    if (c >= 0.8) return 'var(--accent)';
    if (c >= 0.7) return 'var(--warning)';
    return 'var(--danger)';
  };

  return (
    <>
      <div className="page-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <div>
          <h2>知识原子</h2>
          <p>待验证和低置信度的知识条目</p>
        </div>
        <button className="btn btn-secondary btn-sm" onClick={fetchAtoms} disabled={loading}>
          <RefreshCw size={14} />
          刷新
        </button>
      </div>

      {loading && (
        <div className="empty-state">
          <div className="loading-spinner" style={{ width: 32, height: 32 }} />
          <p style={{ marginTop: 12 }}>加载中...</p>
        </div>
      )}

      {error && (
        <div className="card" style={{ borderColor: 'var(--danger)' }}>
          <p style={{ color: 'var(--danger)' }}>{error}</p>
        </div>
      )}

      {!loading && !error && atoms.length === 0 && (
        <div className="empty-state">
          <Database size={48} />
          <h3>暂无待验证原子</h3>
          <p>所有知识原子都已验证，或尚未上传文档</p>
        </div>
      )}

      {!loading && atoms.length > 0 && (
        <div className="card" style={{ padding: 0, overflow: 'hidden' }}>
          <table className="atoms-table">
            <thead>
              <tr>
                <th>主体</th>
                <th>类型</th>
                <th>谓词</th>
                <th>对象</th>
                <th>置信度</th>
                <th>状态</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              {atoms.map((atom) => (
                <tr key={atom.id}>
                  <td className="subject">{atom.subject}</td>
                  <td>
                    <span className="tag">{atom.subject_type}</span>
                  </td>
                  <td>{atom.predicate}</td>
                  <td style={{ maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {atom.object}
                  </td>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <div className="confidence-bar">
                        <div
                          className="confidence-fill"
                          style={{
                            width: `${atom.confidence * 100}%`,
                            background: confidenceColor(atom.confidence),
                          }}
                        />
                      </div>
                      <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                        {Math.round(atom.confidence * 100)}%
                      </span>
                    </div>
                  </td>
                  <td>
                    {atom.validated ? (
                      <span className="badge badge-success">已验证</span>
                    ) : (
                      <span className="badge badge-warning">待验证</span>
                    )}
                  </td>
                  <td>
                    {!atom.validated && (
                      <button
                        className="btn btn-secondary btn-sm"
                        onClick={() => handleValidate(atom.id)}
                        style={{ padding: '4px 10px', fontSize: 12 }}
                      >
                        <CheckCircle size={12} />
                        验证
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
